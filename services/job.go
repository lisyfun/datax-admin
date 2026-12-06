package services

import (
	"context"
	"datax-admin/models"
	"datax-admin/types"
	"datax-admin/utils/cron"
	"datax-admin/utils/logger"
	"datax-admin/utils/secret"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// JobService 任务服务
type JobService struct {
	scheduler *cron.Scheduler

	// 正在执行的任务，用于停止与防止定时任务重入
	runMu   sync.Mutex
	running map[uint]context.CancelFunc

	// 按历史记录 ID 追踪运行中的执行上下文，用于手动停止单次执行
	execMu            sync.Mutex
	runningExecutions map[uint]context.CancelFunc
}

// ErrShellJobDisabled 表示 Shell 任务在当前安全策略下未启用。
// 同步校验（CreateJob/UpdateJob/ExecuteJob/StartJob）与异步执行共用同一文案，便于控制器映射为 4xx。
var ErrShellJobDisabled = errors.New("Shell 任务未启用，请在「任务管理 - Shell 安全策略」中开启")

var (
	jobServiceInstance *JobService
	jobServiceOnce     sync.Once
)

// GetJobService 获取任务服务的单例实例
func GetJobService() *JobService {
	jobServiceOnce.Do(func() {
		jobServiceInstance = &JobService{
			scheduler:         cron.NewScheduler(),
			running:           make(map[uint]context.CancelFunc),
			runningExecutions: make(map[uint]context.CancelFunc),
		}
		jobServiceInstance.scheduler.Start() // 启动调度器

		// 记录调度器启动
		logger.Info("任务调度器已启动")
	})
	return jobServiceInstance
}

// NewJobService 创建任务服务 (为保持兼容性保留)
func NewJobService() *JobService {
	return GetJobService()
}

// InitJobScheduler 初始化任务调度器，加载所有运行中的任务
func (s *JobService) InitJobScheduler() error {
	var jobs []models.Job

	// 获取所有状态为"运行中"的任务
	if err := models.DB.Where("status = ?", models.JobStatusRunning).Find(&jobs).Error; err != nil {
		return fmt.Errorf("加载运行中的任务失败: %v", err)
	}

	logger.Info("正在加载 %d 个运行中的任务...", len(jobs))

	// 将所有运行中的任务添加到调度器
	for _, job := range jobs {
		jobCopy := job // 创建副本避免闭包问题

		// Shell 任务默认关闭：若当前 DB 策略未开启 Shell 任务，则不再调度执行
		shellEnabled, policyErr := GetShellPolicyService().IsShellEnabled()
		if jobCopy.Type == models.JobTypeShell && (policyErr != nil || !shellEnabled) {
			logger.Info("Shell 任务已被安全策略禁用，跳过加载任务 [%s] (ID: %d)", job.Name, job.ID)
			if updateErr := models.DB.Model(&jobCopy).Update("status", models.JobStatusStop).Error; updateErr != nil {
				logger.Info("更新任务状态失败: %v", updateErr)
			}
			continue
		}

		// 添加到调度器
		if err := s.scheduler.AddJob(
			fmt.Sprintf("job_%d", jobCopy.ID),
			jobCopy.CronExpr,
			func() {
				s.executeJob(&jobCopy)
			},
		); err != nil {
			logger.Info("添加任务 [%s] (ID: %d) 到调度器失败: %v", job.Name, job.ID, err)
			// 如果添加失败，将任务状态更新为停止
			if updateErr := models.DB.Model(&jobCopy).Update("status", models.JobStatusStop).Error; updateErr != nil {
				logger.Info("更新任务状态失败: %v", updateErr)
			}
		} else {
			logger.Info("成功加载任务 [%s] (ID: %d), Cron表达式: %s", job.Name, job.ID, job.CronExpr)
		}
	}

	return nil
}

// CreateJob 创建任务
func (s *JobService) CreateJob(req *types.CreateJobRequest, userID uint) error {
	// 验证Cron表达式
	if !cron.IsValidCronExpr(req.CronExpr) {
		return errors.New("无效的Cron表达式")
	}

	// 验证并序列化任务参数
	params, err := s.validateAndSerializeParams(req.Type, req.Params)
	if err != nil {
		return err
	}
	// 参数可能包含数据库口令等凭据，落库前使用 AES-GCM 加密。
	// secret.Decrypt 对历史明文原样返回，因此升级前创建的旧任务仍可执行。
	encryptedParams, err := secret.Encrypt(params)
	if err != nil {
		return fmt.Errorf("加密任务参数失败: %v", err)
	}

	job := &models.Job{
		Name:        req.Name,
		Type:        models.JobType(req.Type),
		Description: req.Description,
		CronExpr:    req.CronExpr,
		Timeout:     req.Timeout,
		RetryCount:  req.RetryCount,
		RetryDelay:  req.RetryDelay,
		Params:      encryptedParams,
		Creator:     userID,
		Status:      models.JobStatusStop,
	}

	return models.DB.Create(job).Error
}

// UpdateJob 更新任务
func (s *JobService) UpdateJob(jobID uint, req *types.UpdateJobRequest, userID uint) error {
	var job models.Job
	if err := models.DB.First(&job, jobID).Error; err != nil {
		return err
	}

	// 如果任务正在运行，不允许更新
	if job.Status == models.JobStatusRunning {
		return errors.New("任务正在运行，无法更新")
	}

	// 只更新请求中显式提供的字段，避免局部更新把其它字段覆盖为空值
	updates := map[string]any{
		"updater":    userID,
		"updated_at": time.Now(),
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return errors.New("任务名称不能为空")
		}
		updates["name"] = name
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.CronExpr != nil {
		if !cron.IsValidCronExpr(*req.CronExpr) {
			return errors.New("无效的Cron表达式")
		}
		updates["cron_expr"] = *req.CronExpr
	}
	if req.Timeout != nil {
		updates["timeout"] = *req.Timeout
	}
	if req.RetryCount != nil {
		updates["retry_count"] = *req.RetryCount
	}
	if req.RetryDelay != nil {
		updates["retry_delay"] = *req.RetryDelay
	}
	if req.Params != nil {
		params, err := s.validateAndSerializeParams(string(job.Type), req.Params)
		if err != nil {
			return err
		}
		encryptedParams, err := secret.Encrypt(params)
		if err != nil {
			return fmt.Errorf("加密任务参数失败: %v", err)
		}
		updates["params"] = encryptedParams
	}

	return models.DB.Model(&job).Updates(updates).Error
}

// DeleteJob 删除任务
func (s *JobService) DeleteJob(jobID uint) error {
	var job models.Job
	if err := models.DB.First(&job, jobID).Error; err != nil {
		return err
	}

	// 如果任务正在运行，不允许删除
	if job.Status == models.JobStatusRunning {
		return errors.New("任务正在运行，无法删除")
	}

	// 停止定时任务
	s.scheduler.Remove(fmt.Sprintf("job_%d", jobID))

	return models.DB.Delete(&job).Error
}

// StartJob 启动任务
func (s *JobService) StartJob(jobID uint) error {
	var job models.Job
	if err := models.DB.First(&job, jobID).Error; err != nil {
		return err
	}

	if job.Status == models.JobStatusRunning {
		return errors.New("任务已在运行")
	}

	// 同步校验任务是否允许执行（含 Shell 任务未启用），
	// 避免先返回“启动成功”再由异步执行拒绝。
	if err := s.validateExecutable(&job); err != nil {
		return err
	}

	// 创建任务副本，避免闭包引用问题
	jobCopy := job

	// 添加到调度器
	if err := s.scheduler.AddJob(fmt.Sprintf("job_%d", jobCopy.ID), jobCopy.CronExpr, func() {
		s.executeJob(&jobCopy)
	}); err != nil {
		return err
	}

	logger.Info("任务 [%s] (ID: %d) 已添加到调度器, Cron表达式: %s", job.Name, job.ID, job.CronExpr)

	// 更新状态
	return models.DB.Model(&job).Update("status", models.JobStatusRunning).Error
}

// StopJob 停止任务
func (s *JobService) StopJob(jobID uint) error {
	var job models.Job
	if err := models.DB.First(&job, jobID).Error; err != nil {
		return err
	}

	// 从调度器中移除，阻止后续触发
	s.scheduler.Remove(fmt.Sprintf("job_%d", job.ID))

	// 终止正在执行的进程/请求
	s.runMu.Lock()
	cancel, active := s.running[job.ID]
	s.runMu.Unlock()

	// 手动执行时 job.Status 可能仍是 stop，此时只要确实有运行中的实例也允许停止
	if !active && job.Status != models.JobStatusRunning {
		return errors.New("任务未在运行")
	}
	if active {
		cancel()
	}

	if job.Status == models.JobStatusRunning {
		return models.DB.Model(&job).Update("status", models.JobStatusStop).Error
	}
	return nil
}

// beginRun 标记任务开始执行。若任务已在执行则返回 false，避免 cron 重入。
func (s *JobService) beginRun(jobID uint) (context.Context, bool) {
	s.runMu.Lock()
	defer s.runMu.Unlock()

	if _, exists := s.running[jobID]; exists {
		return nil, false
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.running[jobID] = cancel
	return ctx, true
}

// endRun 标记任务执行结束。
func (s *JobService) endRun(jobID uint) {
	s.runMu.Lock()
	defer s.runMu.Unlock()

	if cancel, ok := s.running[jobID]; ok {
		cancel()
		delete(s.running, jobID)
	}
}

func (s *JobService) registerExecution(historyID uint, cancel context.CancelFunc) {
	if historyID == 0 || cancel == nil {
		return
	}
	s.execMu.Lock()
	defer s.execMu.Unlock()
	if s.runningExecutions == nil {
		s.runningExecutions = make(map[uint]context.CancelFunc)
	}
	s.runningExecutions[historyID] = cancel
}

func (s *JobService) unregisterExecution(historyID uint) {
	if historyID == 0 {
		return
	}
	s.execMu.Lock()
	defer s.execMu.Unlock()
	if cancel, ok := s.runningExecutions[historyID]; ok {
		cancel()
		delete(s.runningExecutions, historyID)
	}
}

// CancelExecution 手动停止正在运行中的某次任务执行记录。
func (s *JobService) CancelExecution(historyID uint) error {
	s.execMu.Lock()
	cancel, ok := s.runningExecutions[historyID]
	s.execMu.Unlock()
	if !ok {
		return errors.New("该执行记录未在运行中或已结束")
	}
	cancel()
	return nil
}

// GetJobList 获取任务列表。
// includeParams=false 时不返回任务参数，避免列表接口向低权限用户泄露凭据。
func (s *JobService) GetJobList(req *types.JobListRequest, includeParams bool) (*types.JobListResponse, error) {
	var total int64
	var jobs []models.Job

	query := models.DB.Model(&models.Job{})

	// 添加查询条件
	if req.Keyword != "" {
		query = query.Where("name LIKE ? OR description LIKE ?",
			"%"+req.Keyword+"%", "%"+req.Keyword+"%")
	}
	if req.Type != "" {
		query = query.Where("type = ?", req.Type)
	}
	if req.Status != nil {
		query = query.Where("status = ?", *req.Status)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 10
	} else if pageSize > 100 {
		pageSize = 100
	}

	// 获取分页数据
	if err := query.Limit(pageSize).Offset((page - 1) * pageSize).
		Order("id DESC").Find(&jobs).Error; err != nil {
		return nil, err
	}

	// 按权限决定是否返回参数；参数在库中为密文，需先解密。
	for i := range jobs {
		if !includeParams {
			jobs[i].Params = ""
			continue
		}
		if jobs[i].Params == "" {
			continue
		}
		plain, err := secret.Decrypt(jobs[i].Params)
		if err != nil {
			logger.Info("解密任务参数失败 (ID: %d): %v", jobs[i].ID, err)
			jobs[i].Params = ""
			continue
		}
		jobs[i].Params = plain
	}

	return &types.JobListResponse{
		Total: total,
		Items: jobs,
	}, nil
}

// GetJobDetail 获取单个任务。
// includeParams=false 时不返回参数，避免泄露其中的凭据。
func (s *JobService) GetJobDetail(jobID uint, includeParams bool) (*models.Job, error) {
	var job models.Job
	if err := models.DB.First(&job, jobID).Error; err != nil {
		return nil, err
	}
	if includeParams && job.Params != "" {
		plain, err := secret.Decrypt(job.Params)
		if err != nil {
			return nil, fmt.Errorf("解密任务参数失败: %v", err)
		}
		job.Params = plain
	} else if !includeParams {
		job.Params = ""
	}
	return &job, nil
}

// GetJobType 获取任务类型，用于执行/编辑前的权限判断。
func (s *JobService) GetJobType(jobID uint) (models.JobType, error) {
	var job models.Job
	if err := models.DB.Select("id", "type").First(&job, jobID).Error; err != nil {
		return "", err
	}
	return job.Type, nil
}

// GetJobHistoryList 获取任务执行历史列表
func (s *JobService) GetJobHistoryList(req *types.JobHistoryListRequest) (*types.JobHistoryListResponse, error) {
	var items []struct {
		models.JobHistory
		JobName string `json:"job_name"`
	}

	query := models.DB.Model(&models.JobHistory{}).
		Select("job_histories.*, jobs.name as job_name").
		Joins("LEFT JOIN jobs ON jobs.id = job_histories.job_id")

	// 构建查询条件
	if req.JobID != nil {
		query = query.Where("job_histories.job_id = ?", *req.JobID)
	}
	if req.Status != nil {
		query = query.Where("job_histories.status = ?", *req.Status)
	}
	if req.Keyword != "" {
		query = query.Where("jobs.name LIKE ?", "%"+req.Keyword+"%")
	}
	if !req.StartTime.IsZero() {
		query = query.Where("start_time >= ?", req.StartTime)
	}
	if !req.EndTime.IsZero() {
		query = query.Where("end_time <= ?", req.EndTime)
	}

	// 获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 10
	} else if pageSize > 100 {
		pageSize = 100
	}

	// 添加排序和分页
	if err := query.Order("job_histories.id DESC").
		Limit(pageSize).
		Offset((page - 1) * pageSize).
		Find(&items).Error; err != nil {
		return nil, err
	}

	// 转换为 JobHistory 切片并读取日志文件
	histories := make([]models.JobHistory, len(items))
	for i, item := range items {
		histories[i] = item.JobHistory
		histories[i].JobName = item.JobName

		// 列表默认不读取日志文件，避免每条记录都做一次磁盘 IO；
		// 日志通过 /jobs/history/:id 详情接口按需获取。
		if req.IncludeLog {
			if err := histories[i].ReadLogFromFile(); err != nil {
				logger.Info("读取任务日志文件失败 (ID: %d): %v", histories[i].ID, err)
				histories[i].Output = ""
				histories[i].Error = ""
			}
		} else {
			histories[i].Output = ""
			histories[i].Error = ""
		}
	}

	return &types.JobHistoryListResponse{
		Total: total,
		Items: histories,
	}, nil
}

// GetJobHistoryMeta 获取任务执行历史元数据（不读取日志文件），
// 供 SSE 轮询结合文件 stat 判断是否需要重新读取日志文件。
func (s *JobService) GetJobHistoryMeta(historyID uint) (*models.JobHistory, error) {
	var item struct {
		models.JobHistory
		JobName string `json:"job_name"`
	}

	if err := models.DB.Model(&models.JobHistory{}).
		Select("job_histories.*, jobs.name as job_name").
		Joins("LEFT JOIN jobs ON jobs.id = job_histories.job_id").
		Where("job_histories.id = ?", historyID).
		First(&item).Error; err != nil {
		return nil, err
	}

	history := item.JobHistory
	history.JobName = item.JobName
	return &history, nil
}

// GetJobHistoryDetail 获取任务执行历史详情
func (s *JobService) GetJobHistoryDetail(historyID uint) (*models.JobHistory, error) {
	history, err := s.GetJobHistoryMeta(historyID)
	if err != nil {
		return nil, err
	}

	// 从文件读取日志内容
	if err := history.ReadLogFromFile(); err != nil {
		logger.Info("读取任务日志文件失败 (ID: %d): %v", history.ID, err)
		// 如果读取失败，设置默认值
		history.Output = ""
		history.Error = ""
	}

	return history, nil
}

// validateAndSerializeParams 验证并序列化任务参数
func (s *JobService) validateAndSerializeParams(jobType string, params any) (string, error) {
	var err error
	switch models.JobType(jobType) {
	case models.JobTypeShell:
		var shellParams models.JobShellParams
		if err = mapToStruct(params, &shellParams); err != nil {
			return "", err
		}
		if err = ValidateShellParams(&shellParams); err != nil {
			return "", err
		}
		// 通过 DB 动态管理的 AST 安全策略校验（启用状态、解释器、工作目录、命令白/黑名单、防绕过语法）
		if err = GetShellPolicyService().ValidateShellJobParams(&shellParams); err != nil {
			return "", err
		}
		var data []byte
		data, err = json.Marshal(shellParams)
		if err != nil {
			return "", err
		}
		return string(data), nil
	case models.JobTypeHTTP:
		var httpParams models.JobHTTPParams
		if err = mapToStruct(params, &httpParams); err != nil {
			return "", err
		}
		if httpParams.URL == "" {
			return "", errors.New("HTTP URL不能为空")
		}
		if httpParams.Method == "" {
			httpParams.Method = "GET"
		}
		var data []byte
		data, err = json.Marshal(httpParams)
		if err != nil {
			return "", err
		}
		return string(data), nil
	case models.JobTypeDataX:
		var dataxParams models.JobDataXParams
		if err = mapToStruct(params, &dataxParams); err != nil {
			return "", err
		}
		if dataxParams.JobConfig == "" {
			return "", errors.New("DataX任务配置不能为空")
		}
		data, err := json.Marshal(dataxParams)
		if err != nil {
			return "", err
		}
		return string(data), nil
	default:
		return "", errors.New("不支持的任务类型")
	}
}

// executeJob 执行任务
func (s *JobService) executeJob(job *models.Job) {
	// 同一个任务不允许并发执行
	ctx, started := s.beginRun(job.ID)
	if !started {
		logger.Info("任务 [%s] (ID: %d) 仍在执行，跳过本次触发", job.Name, job.ID)
		return
	}
	defer s.endRun(job.ID)

	logger.Info("开始执行任务: [%s] (ID: %d)", job.Name, job.ID)

	history := &models.JobHistory{
		JobID:     job.ID,
		StartTime: time.Now(),
		EndTime:   nil, // 设置为nil，表示任务还未结束
		Status:    -1,  // -1 表示正在执行中
	}

	// 立即插入历史记录，让用户能看到任务正在执行
	if err := models.DB.Create(history).Error; err != nil {
		logger.Info("创建任务历史记录失败 [%s] (ID: %d): %v", job.Name, job.ID, err)
		return
	}

	logger.Info("任务历史记录已创建: [%s] (ID: %d), 历史记录ID: %d", job.Name, job.ID, history.ID)

	execCtx, execCancel := context.WithCancel(ctx)
	s.registerExecution(history.ID, execCancel)
	defer s.unregisterExecution(history.ID)

	// 执行任务并记录结果
	defer func() {
		// 添加panic恢复
		if r := recover(); r != nil {
			history.Status = 0
			// 对于panic情况，也需要写入日志文件
			if logErr := history.WriteLogToFile("", fmt.Sprintf("任务执行panic: %v", r)); logErr != nil {
				logger.Info("写入panic日志文件失败: %v", logErr)
			}
			logger.Info("任务执行panic: [%s] (ID: %d): %v", job.Name, job.ID, r)
		}

		endTime := time.Now()
		history.EndTime = &endTime
		history.Duration = endTime.Sub(history.StartTime).Milliseconds()

		logger.Info("任务执行完成: [%s] (ID: %d), 状态: %d, 耗时: %dms",
			job.Name, job.ID, history.Status, history.Duration)

		// 更新已存在的历史记录而不是创建新记录
		maxRetries := 3
		for i := 0; i < maxRetries; i++ {
			if err := models.DB.Model(history).Updates(map[string]interface{}{
				"status":   history.Status,
				"end_time": history.EndTime,
				"duration": history.Duration,
				"log_path": history.LogPath,
			}).Error; err != nil {
				if i == maxRetries-1 {
					// 如果是最后一次重试，记录错误
					logger.Info("更新任务历史记录失败 [%s] (ID: %d): %v", job.Name, job.ID, err)
				}
				// 等待一小段时间后重试
				time.Sleep(time.Second * time.Duration(i+1))
				continue
			}
			break
		}
	}()

	// 参数在库中可能为密文（历史数据为明文，Decrypt 会原样返回）
	rawParams, err := secret.Decrypt(job.Params)
	if err != nil {
		history.Status = 0
		if logErr := history.WriteLogToFile("", fmt.Sprintf("解密任务参数失败: %v", err)); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}

	var params any
	if err := json.Unmarshal([]byte(rawParams), &params); err != nil {
		history.Status = 0
		errorMsg := fmt.Sprintf("解析任务参数失败: %v", err)
		if logErr := history.WriteLogToFile("", errorMsg); logErr != nil {
			logger.Info("写入日志文件失败: %v", logErr)
		}
		return
	}

	// 根据任务类型执行不同的逻辑
	switch job.Type {
	case models.JobTypeShell:
		// 再次兜底校验：读取最新 DB 安全策略，避免策略关闭后仍通过已调度任务执行 Shell 命令
		shellEnabled, policyErr := GetShellPolicyService().IsShellEnabled()
		if policyErr != nil || !shellEnabled {
			history.Status = 0
			if logErr := history.WriteLogToFile("", ErrShellJobDisabled.Error()+"，拒绝执行"); logErr != nil {
				logger.Info("写入日志文件失败: %v", logErr)
			}
			return
		}
		s.executeShellJob(execCtx, job, params, history)
	case models.JobTypeHTTP:
		s.executeHTTPJob(execCtx, job, params, history)
	case models.JobTypeDataX:
		s.executeDataXJob(execCtx, job, params, history)
	}
}

// 辅助函数：将map转换为结构体
func mapToStruct(in any, out any) error {
	bytes, err := json.Marshal(in)
	if err != nil {
		return err
	}
	return json.Unmarshal(bytes, out)
}

// validateExecutable 校验任务在当前安全策略下是否允许执行。
// 必须在返回成功响应前同步调用：拒绝原因不能等到异步执行阶段才产生，
// 否则接口会返回 200 而实际未执行。
func (s *JobService) validateExecutable(job *models.Job) error {
	if job.Status == models.JobStatusDisabled {
		return errors.New("任务已禁用")
	}
	if job.Type == models.JobTypeShell {
		shellEnabled, err := GetShellPolicyService().IsShellEnabled()
		if err != nil {
			return err
		}
		if !shellEnabled {
			return ErrShellJobDisabled
		}
		// 若已有任务参数，按最新 DB 安全策略重新做 AST 校验（防止策略收紧后旧任务绕过）
		if job.Params != "" {
			rawParams, decErr := secret.Decrypt(job.Params)
			if decErr != nil {
				return fmt.Errorf("解密任务参数失败: %v", decErr)
			}
			var shellParams models.JobShellParams
			if unmarshalErr := json.Unmarshal([]byte(rawParams), &shellParams); unmarshalErr != nil {
				return fmt.Errorf("解析Shell参数失败: %v", unmarshalErr)
			}
			if err := ValidateShellParams(&shellParams); err != nil {
				return err
			}
			if err := GetShellPolicyService().ValidateShellJobParams(&shellParams); err != nil {
				return err
			}
		}
	}
	return nil
}

// JobExecutableCheck 批量执行前的单个任务校验结果。
type JobExecutableCheck struct {
	ID     uint
	Type   models.JobType
	Reason string // 非空表示拒绝执行的原因
}

// CheckJobsExecutable 批量执行前的同步校验。
// 一次性返回所有任务的类型与拒绝原因，避免部分任务已执行后才报错。
func (s *JobService) CheckJobsExecutable(jobIDs []uint) ([]JobExecutableCheck, error) {
	checks := make([]JobExecutableCheck, 0, len(jobIDs))
	for _, jobID := range jobIDs {
		var job models.Job
		if err := models.DB.Select("id", "type", "status", "params").First(&job, jobID).Error; err != nil {
			return nil, err
		}
		check := JobExecutableCheck{ID: job.ID, Type: job.Type}
		if err := s.validateExecutable(&job); err != nil {
			check.Reason = err.Error()
		}
		checks = append(checks, check)
	}
	return checks, nil
}

// ExecuteJob 手动执行任务
func (s *JobService) ExecuteJob(jobID uint) error {
	var job models.Job
	if err := models.DB.First(&job, jobID).Error; err != nil {
		return err
	}

	// 同步校验任务状态与 Shell 开关，拒绝时直接返回错误（不再产生虚假的成功历史）
	if err := s.validateExecutable(&job); err != nil {
		return err
	}

	// 异步执行任务
	go s.executeJob(&job)

	return nil
}

// CleanJobHistory 清理任务历史
func (s *JobService) CleanJobHistory(beforeTime time.Time) error {
	var histories []models.JobHistory

	// 先查询要删除的记录，获取日志文件路径
	query := models.DB.Model(&models.JobHistory{})
	if beforeTime.IsZero() {
		// 清理全部历史记录
		query = query.Where("1 = 1")
	} else {
		query = query.Where("created_at < ?", beforeTime)
	}

	if err := query.Find(&histories).Error; err != nil {
		return err
	}

	// 删除对应的日志文件
	for _, history := range histories {
		if history.LogPath == "" {
			continue
		}
		if err := removeJobLogFile(history.LogPath); err != nil && !os.IsNotExist(err) {
			logger.Info("删除日志文件失败: %s, 错误: %v", history.LogPath, err)
		}
	}

	// 删除数据库记录
	if beforeTime.IsZero() {
		return models.DB.Where("1 = 1").Delete(&models.JobHistory{}).Error
	}
	return models.DB.Where("created_at < ?", beforeTime).Delete(&models.JobHistory{}).Error
}

// removeJobLogFile 仅允许删除 logs/jobs 目录下的日志文件，
// 避免数据库中 LogPath 被篡改后删除任意文件。
func removeJobLogFile(path string) error {
	if path == "" {
		return nil
	}
	baseAbs, err := filepath.Abs(filepath.Join("logs", "jobs"))
	if err != nil {
		return err
	}
	pathAbs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(baseAbs, pathAbs)
	if err != nil {
		return err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return fmt.Errorf("拒绝删除任务日志目录之外的文件: %s", path)
	}
	return os.Remove(pathAbs)
}
