package controllers

import (
	"datax-admin/middleware"
	"datax-admin/models"
	"datax-admin/services"
	"datax-admin/types"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// jobSafeMessages 任务服务返回的、允许直接展示给用户的业务提示。
// 其余错误（数据库/SQL/路径等）只写服务端日志。
var jobSafeMessages = []string{
	"无效的Cron表达式",
	"任务正在运行，无法更新",
	"任务名称不能为空",
	"任务正在运行，无法删除",
	"任务已在运行",
	"任务已禁用",
	"任务未在运行",
	services.ErrShellJobDisabled.Error(),
	"shell命令不能为空",
	"Shell 命令不在允许的白名单中",
	"HTTP URL不能为空",
	"DataX任务配置不能为空",
	"不支持的任务类型",
	"任务不存在",
	"该执行记录未在运行中或已结束",
}

// isShellSecurityError 判断是否为 Shell 参数/AST 安全策略拦截错误（可直接向用户展示具体拦截原因）。
func isShellSecurityError(err error) bool {
	if err == nil {
		return false
	}
	if services.IsShellPolicyError(err) || errors.Is(err, services.ErrShellJobDisabled) {
		return true
	}
	msg := err.Error()
	return strings.HasPrefix(msg, "高危命令已被安全策略拦截") ||
		strings.HasPrefix(msg, "不支持的脚本解释器") ||
		strings.HasPrefix(msg, "高危环境变量已被安全策略拦截") ||
		strings.HasPrefix(msg, "非法的环境变量名") ||
		strings.Contains(msg, "包含非法空字符")
}

func shellSecurityStatusCode(err error) int {
	if errors.Is(err, services.ErrShellJobDisabled) {
		return http.StatusForbidden
	}
	return http.StatusBadRequest
}

// JobController 任务控制器
type JobController struct {
	jobService *services.JobService
}

// NewJobController 创建任务控制器
func NewJobController() *JobController {
	return &JobController{
		jobService: services.NewJobService(),
	}
}

// requireShellPermission 校验 Shell 任务操作权限。
// Shell 任务等价于服务器命令执行，必须使用独立权限 job.shell.execute，
// 不能仅凭普通任务权限（job.list.execute 等）操作。
func (c *JobController) requireShellPermission(ctx *gin.Context) bool {
	ok, err := middleware.HasAnyPermissionContext(ctx, "job.shell.execute")
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "权限校验失败"})
		return false
	}
	if !ok {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "无权操作 Shell 任务，需要 job.shell.execute 权限"})
		return false
	}
	return true
}

// requireShellPermissionIfNeeded 若任务类型为 shell 则校验独立权限。
func (c *JobController) requireShellPermissionIfNeeded(ctx *gin.Context, jobType models.JobType) bool {
	if jobType == models.JobTypeShell {
		return c.requireShellPermission(ctx)
	}
	return true
}

// CreateJob 创建任务
func (c *JobController) CreateJob(ctx *gin.Context) {
	var req types.CreateJobRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	if !c.requireShellPermissionIfNeeded(ctx, models.JobType(req.Type)) {
		return
	}

	userID := ctx.GetUint("userID")
	if err := c.jobService.CreateJob(&req, userID); err != nil {
		if isShellSecurityError(err) {
			ctx.JSON(shellSecurityStatusCode(err), gin.H{"error": err.Error()})
			return
		}
		respondClientError(ctx, http.StatusBadRequest, err, "任务创建失败", jobSafeMessages...)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "任务创建成功"})
}

// UpdateJob 更新任务
func (c *JobController) UpdateJob(ctx *gin.Context) {
	jobID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的任务ID"})
		return
	}

	// 修改已有任务参数属于执行面操作：Shell 任务必须持有 job.shell.execute，
	// 防止普通任务编辑权限被用来把任意命令塞进 Shell 任务（职责分离）。
	jobType, err := c.jobService.GetJobType(uint(jobID))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "任务不存在"})
		return
	}
	if !c.requireShellPermissionIfNeeded(ctx, jobType) {
		return
	}

	var req types.UpdateJobRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	userID := ctx.GetUint("userID")
	if err := c.jobService.UpdateJob(uint(jobID), &req, userID); err != nil {
		if isShellSecurityError(err) {
			ctx.JSON(shellSecurityStatusCode(err), gin.H{"error": err.Error()})
			return
		}
		respondClientError(ctx, http.StatusBadRequest, err, "任务更新失败", jobSafeMessages...)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "任务更新成功"})
}

// DeleteJob 删除任务
func (c *JobController) DeleteJob(ctx *gin.Context) {
	jobID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的任务ID"})
		return
	}

	if err := c.jobService.DeleteJob(uint(jobID)); err != nil {
		respondClientError(ctx, http.StatusBadRequest, err, "任务删除失败", jobSafeMessages...)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "任务删除成功"})
}

// StartJob 启动任务
func (c *JobController) StartJob(ctx *gin.Context) {
	jobID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的任务ID"})
		return
	}

	jobType, err := c.jobService.GetJobType(uint(jobID))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "任务不存在"})
		return
	}
	if !c.requireShellPermissionIfNeeded(ctx, jobType) {
		return
	}

	if err := c.jobService.StartJob(uint(jobID)); err != nil {
		if isShellSecurityError(err) {
			ctx.JSON(shellSecurityStatusCode(err), gin.H{"error": err.Error()})
			return
		}
		respondClientError(ctx, http.StatusBadRequest, err, "任务启动失败", jobSafeMessages...)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "任务启动成功"})
}

// StopJob 停止任务
func (c *JobController) StopJob(ctx *gin.Context) {
	jobID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的任务ID"})
		return
	}

	if err := c.jobService.StopJob(uint(jobID)); err != nil {
		respondClientError(ctx, http.StatusBadRequest, err, "任务停止失败", jobSafeMessages...)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "任务停止成功"})
}

// GetJobList 获取任务列表
func (c *JobController) GetJobList(ctx *gin.Context) {
	var req types.JobListRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	// 任务参数可能包含数据库口令等凭据，只有持有 job.list.params 的用户才能看到明文
	includeParams, err := middleware.HasAnyPermissionContext(ctx, "job.list.params")
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "权限校验失败"})
		return
	}

	resp, err := c.jobService.GetJobList(&req, includeParams)
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "获取任务列表失败", err)
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

// GetJobDetail 获取任务详情
func (c *JobController) GetJobDetail(ctx *gin.Context) {
	jobID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的任务ID"})
		return
	}

	includeParams, err := middleware.HasAnyPermissionContext(ctx, "job.list.params")
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "权限校验失败"})
		return
	}

	job, err := c.jobService.GetJobDetail(uint(jobID), includeParams)
	if err != nil {
		respondClientError(ctx, http.StatusNotFound, err, "任务不存在", "任务不存在")
		return
	}

	ctx.JSON(http.StatusOK, job)
}

// GetJobHistoryList 获取任务执行历史列表
func (c *JobController) GetJobHistoryList(ctx *gin.Context) {
	var req types.JobHistoryListRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	resp, err := c.jobService.GetJobHistoryList(&req)
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "获取执行历史失败", err)
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

// GetJobHistoryDetail 获取任务执行历史详情
func (c *JobController) GetJobHistoryDetail(ctx *gin.Context) {
	historyID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的历史记录ID"})
		return
	}

	resp, err := c.jobService.GetJobHistoryDetail(uint(historyID))
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "获取执行历史详情失败", err)
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

// CancelJobHistory 手动停止正在运行中的任务执行记录
func (c *JobController) CancelJobHistory(ctx *gin.Context) {
	historyID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的历史记录ID"})
		return
	}

	if err := c.jobService.CancelExecution(uint(historyID)); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "已发送停止指令"})
}

// StreamJobHistoryLog 通过 SSE 实时推送任务执行日志
func (c *JobController) StreamJobHistoryLog(ctx *gin.Context) {
	historyID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的历史记录ID"})
		return
	}

	ctx.Header("Content-Type", "text/event-stream; charset=utf-8")
	ctx.Header("Cache-Control", "no-cache")
	ctx.Header("Connection", "keep-alive")
	ctx.Header("X-Accel-Buffering", "no")
	ctx.Status(http.StatusOK)

	writeSSE := func(event string, payload any) bool {
		data, marshalErr := json.Marshal(payload)
		if marshalErr != nil {
			return false
		}
		if _, writeErr := fmt.Fprintf(ctx.Writer, "event: %s\ndata: %s\n\n", event, data); writeErr != nil {
			return false
		}
		ctx.Writer.Flush()
		return true
	}

	type streamPayload struct {
		Output   string `json:"output"`
		Error    string `json:"error"`
		Status   int    `json:"status"`
		Duration int64  `json:"duration"`
	}

	statLog := func(path string) (int64, time.Time, bool) {
		if path == "" {
			return 0, time.Time{}, false
		}
		info, statErr := os.Stat(path)
		if statErr != nil {
			return 0, time.Time{}, false
		}
		return info.Size(), info.ModTime(), true
	}

	history, err := c.jobService.GetJobHistoryDetail(uint(historyID))
	if err != nil {
		writeSSE("error", gin.H{"error": "获取执行记录失败"})
		return
	}

	lastOutput := history.Output
	lastError := history.Error
	lastStatus := history.Status
	lastLogPath := history.LogPath
	lastSize, lastModTime, lastHasFile := statLog(lastLogPath)

	payload := streamPayload{
		Output:   history.Output,
		Error:    history.Error,
		Status:   history.Status,
		Duration: history.Duration,
	}
	if !writeSSE("log", payload) {
		return
	}
	if history.Status != -1 {
		writeSSE("done", payload)
		return
	}

	ticker := time.NewTicker(400 * time.Millisecond)
	defer ticker.Stop()
	idleTicks := 0

	for {
		select {
		case <-ctx.Request.Context().Done():
			return
		case <-ticker.C:
			current, fetchErr := c.jobService.GetJobHistoryMeta(uint(historyID))
			if fetchErr != nil {
				writeSSE("error", gin.H{"error": "读取日志失败"})
				return
			}

			size, modTime, hasFile := statLog(current.LogPath)
			fileChanged := current.LogPath != lastLogPath || hasFile != lastHasFile ||
				(hasFile && (size != lastSize || !modTime.Equal(lastModTime)))
			statusChanged := current.Status != lastStatus

			curOutput := lastOutput
			curError := lastError
			if fileChanged || statusChanged {
				if readErr := current.ReadLogFromFile(); readErr == nil {
					curOutput = current.Output
					curError = current.Error
				}
				lastLogPath = current.LogPath
				lastSize = size
				lastModTime = modTime
				lastHasFile = hasFile
			}

			changed := curOutput != lastOutput || curError != lastError || statusChanged
			if changed {
				idleTicks = 0
				lastOutput = curOutput
				lastError = curError
				lastStatus = current.Status
				p := streamPayload{
					Output:   curOutput,
					Error:    curError,
					Status:   current.Status,
					Duration: current.Duration,
				}
				if !writeSSE("log", p) {
					return
				}
				if current.Status != -1 {
					writeSSE("done", p)
					return
				}
			} else if current.Status != -1 {
				writeSSE("done", streamPayload{
					Output:   curOutput,
					Error:    curError,
					Status:   current.Status,
					Duration: current.Duration,
				})
				return
			} else {
				idleTicks++
				if idleTicks >= 35 { // ~14s 保活注释，防止反向代理超时断开
					idleTicks = 0
					if _, pingErr := fmt.Fprint(ctx.Writer, ": ping\n\n"); pingErr != nil {
						return
					}
					ctx.Writer.Flush()
				}
			}
		}
	}
}

// ExecuteJob 执行任务
func (c *JobController) ExecuteJob(ctx *gin.Context) {
	jobID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的任务ID"})
		return
	}

	jobType, err := c.jobService.GetJobType(uint(jobID))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "任务不存在"})
		return
	}
	if !c.requireShellPermissionIfNeeded(ctx, jobType) {
		return
	}

	if err := c.jobService.ExecuteJob(uint(jobID)); err != nil {
		if isShellSecurityError(err) {
			ctx.JSON(shellSecurityStatusCode(err), gin.H{"error": err.Error()})
			return
		}
		respondClientError(ctx, http.StatusBadRequest, err, "任务执行失败", jobSafeMessages...)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "任务执行成功"})
}

// CleanJobHistory 清理任务历史
func (c *JobController) CleanJobHistory(ctx *gin.Context) {
	var req struct {
		Days int `json:"days" binding:"required,min=-1"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	var beforeTime time.Time
	if req.Days == -1 {
		// 清理全部历史
		beforeTime = time.Time{}
	} else {
		beforeTime = time.Now().AddDate(0, 0, -req.Days)
	}

	if err := c.jobService.CleanJobHistory(beforeTime); err != nil {
		respondError(ctx, http.StatusInternalServerError, "清理任务历史失败", err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "清理任务历史成功"})
}

// ExecuteJobs 批量执行任务
func (c *JobController) ExecuteJobs(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required,min=1"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	// 先整体校验，避免批量执行到一半才因 Shell 权限不足或任务被拒绝而失败
	checks, err := c.jobService.CheckJobsExecutable(req.IDs)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "任务不存在"})
		return
	}

	hasShellJob := false
	rejected := make([]string, 0)
	for _, check := range checks {
		if check.Type == models.JobTypeShell {
			hasShellJob = true
		}
		if check.Reason != "" {
			rejected = append(rejected, fmt.Sprintf("ID %d（%s）", check.ID, check.Reason))
		}
	}
	if hasShellJob && !c.requireShellPermission(ctx) {
		return
	}
	if len(rejected) > 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "以下任务无法执行，已拒绝批量执行: " + strings.Join(rejected, "；"),
		})
		return
	}

	for _, jobID := range req.IDs {
		if err := c.jobService.ExecuteJob(jobID); err != nil {
			if isShellSecurityError(err) {
				ctx.JSON(shellSecurityStatusCode(err), gin.H{"error": err.Error()})
				return
			}
			respondClientError(ctx, http.StatusBadRequest, err, "任务执行失败", jobSafeMessages...)
			return
		}
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "批量执行任务成功"})
}
