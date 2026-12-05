package models

import (
	"datax-admin/utils/redact"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"sync"
	"time"

	"gorm.io/gorm"
)

// JobType 任务类型
type JobType string

const (
	JobTypeShell JobType = "shell" // Shell 脚本
	JobTypeHTTP  JobType = "http"  // HTTP 请求
	JobTypeDataX JobType = "datax" // DataX 任务
)

// JobStatus 任务状态
type JobStatus int

const (
	JobStatusStop     JobStatus = 0 // 停止
	JobStatusRunning  JobStatus = 1 // 运行中
	JobStatusDisabled JobStatus = 2 // 禁用
)

// Job 任务模型
type Job struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	Name        string         `gorm:"size:100;not null" json:"name"`      // 任务名称
	Type        JobType        `gorm:"size:20;not null" json:"type"`       // 任务类型
	Description string         `gorm:"size:500" json:"description"`        // 任务描述
	CronExpr    string         `gorm:"size:100;not null" json:"cron_expr"` // Cron 表达式
	Status      JobStatus      `gorm:"default:0" json:"status"`            // 任务状态
	Timeout     int            `gorm:"default:0" json:"timeout"`           // 超时时间(秒)
	RetryCount  int            `gorm:"default:0" json:"retry_count"`       // 重试次数
	RetryDelay  int            `gorm:"default:0" json:"retry_delay"`       // 重试间隔(秒)
	Params      string         `gorm:"type:text" json:"params"`            // 任务参数(JSON)
	Creator     uint           `gorm:"not null" json:"creator"`            // 创建者ID
	Updater     uint           `json:"updater"`                            // 更新者ID
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// JobShellParams Shell任务参数
type JobShellParams struct {
	Command     string            `json:"command"`               // 执行命令
	WorkDir     string            `json:"work_dir"`              // 工作目录
	Environment map[string]string `json:"environment"`           // 环境变量
	Interpreter string            `json:"interpreter,omitempty"` // 解释器: ""/bash/sh/python3
	StrictMode  bool              `json:"strict_mode,omitempty"` // 严格模式 (set -euo pipefail)
}

// JobHTTPParams HTTP任务参数
type JobHTTPParams struct {
	URL         string            `json:"url"`          // 请求URL
	Method      string            `json:"method"`       // 请求方法
	Headers     map[string]string `json:"headers"`      // 请求头
	Body        string            `json:"body"`         // 请求体
	SuccessCode []int             `json:"success_code"` // 成功状态码
}

// JobDataXParams DataX任务参数
type JobDataXParams struct {
	JobConfig  string            `json:"job_config"` // 任务JSON配置
	Parameters map[string]string `json:"parameters"` // 任务参数
}

// JobHistory 任务执行历史
type JobHistory struct {
	ID        uint       `json:"id" gorm:"primaryKey"`
	JobID     uint       `json:"job_id"`
	JobName   string     `json:"job_name" gorm:"-"` // 虚拟字段，不存储到数据库
	Status    int        `json:"status"`            // -1:执行中 0:失败 1:成功
	StartTime time.Time  `json:"start_time"`
	EndTime   *time.Time `json:"end_time"`                 // 使用指针类型，允许NULL
	Duration  int64      `json:"duration"`                 // 执行时长(毫秒)
	LogPath   string     `json:"log_path" gorm:"size:500"` // 日志文件路径
	Output    string     `json:"output" gorm:"-"`          // 执行输出（虚拟字段，从文件读取）
	Error     string     `json:"error" gorm:"-"`           // 错误信息（虚拟字段，从文件读取）
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// 任务日志写入锁按稳定标识分片，避免同一历史记录的多个 JobHistory 副本
// 并发追加时互相覆盖。固定分片数可避免为每个日志文件长期保留锁对象。
const jobLogLockStripes = 64

var jobLogLocks [jobLogLockStripes]sync.Mutex

// logLock 返回该历史记录对应的分片锁。
// key 使用创建后即固定不变的字段，避免依赖可能被并发的 LogPath。
func (jh *JobHistory) logLock() *sync.Mutex {
	h := fnv.New32a()
	_, _ = fmt.Fprintf(h, "%d/%d/%d", jh.JobID, jh.ID, jh.StartTime.UnixNano())
	return &jobLogLocks[h.Sum32()%jobLogLockStripes]
}

// TableName 指定表名
func (Job) TableName() string {
	return "jobs"
}

// TableName 指定表名
func (jh *JobHistory) TableName() string {
	return "job_histories"
}

// JobLogData 日志数据结构
type JobLogData struct {
	Output string `json:"output"`
	Error  string `json:"error"`
}

// WriteLogToFile 将日志写入文件
func (jh *JobHistory) WriteLogToFile(output, error string) error {
	mu := jh.logLock()
	mu.Lock()
	defer mu.Unlock()
	return jh.writeLogToFile(output, error)
}

// writeLogToFile 在已持有分片锁的前提下写入日志文件
func (jh *JobHistory) writeLogToFile(output, error string) error {
	// 确保日志目录存在
	logDir := filepath.Join("logs", "jobs")
	if err := os.MkdirAll(logDir, 0750); err != nil {
		return fmt.Errorf("创建日志目录失败: %v", err)
	}

	// 生成日志文件名：job_{job_id}_{history_id}_{timestamp}.json
	var filename string
	if jh.ID == 0 {
		filename = fmt.Sprintf("job_%d_%d.json", jh.JobID, jh.StartTime.UnixNano())
	} else {
		filename = fmt.Sprintf("job_%d_%d_%d.json", jh.JobID, jh.ID, jh.StartTime.Unix())
	}
	jh.LogPath = filepath.Join(logDir, filename)

	// 准备日志数据（写入前统一脱敏，避免命令/配置中的凭据落盘）
	logData := JobLogData{
		Output: redact.Redact(output),
		Error:  redact.Redact(error),
	}

	// 序列化为JSON
	data, err := json.MarshalIndent(logData, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化日志数据失败: %v", err)
	}

	// 原子写入：写入临时文件 -> 重命名
	// 这样可以避免在写入过程中文件被读取导致的内容不完整或JSON解析错误
	tempFile := jh.LogPath + ".tmp"
	if err := os.WriteFile(tempFile, data, 0600); err != nil {
		return fmt.Errorf("写入临时日志文件失败: %v", err)
	}

	if err := os.Rename(tempFile, jh.LogPath); err != nil {
		// 尝试清理临时文件
		_ = os.Remove(tempFile)
		return fmt.Errorf("重命名日志文件失败: %v", err)
	}

	// 如果有ID（已保存到数据库），立即更新log_path字段
	if jh.ID > 0 {
		if err := DB.Model(jh).Update("log_path", jh.LogPath).Error; err != nil {
			// 记录错误但不返回，避免影响主要流程
			return fmt.Errorf("更新日志路径失败: %v", err)
		}
	}

	return nil
}

// AppendLogToFile 追加日志内容到文件（用于实时日志）
func (jh *JobHistory) AppendLogToFile(newOutput, newError string) error {
	newOutput = redact.Redact(newOutput)
	newError = redact.Redact(newError)

	mu := jh.logLock()
	mu.Lock()
	defer mu.Unlock()

	// 如果LogPath为空，先初始化日志文件
	if jh.LogPath == "" {
		if err := jh.writeLogToFile(newOutput, newError); err != nil {
			return fmt.Errorf("初始化日志文件失败: %v", err)
		}
		return nil
	}

	// 读取现有日志内容
	var existingData JobLogData
	if data, err := os.ReadFile(jh.LogPath); err == nil && len(data) > 0 {
		// 如果文件存在，解析现有内容
		if err := json.Unmarshal(data, &existingData); err != nil {
			// 如果解析失败，不要丢弃数据，将原始内容作为Output保留
			// 这种情况下通常意味着文件被截断或包含非JSON内容
			existingData.Output = string(data)
			existingData.Error = fmt.Sprintf("\n[Warning] 日志文件解析失败，原始内容已保留到Output。错误: %v\n", err)
		}
	} else if err != nil && !os.IsNotExist(err) {
		// 如果读取出错（非文件不存在），返回错误
		return fmt.Errorf("读取日志文件失败: %v", err)
	}
	// 如果文件不存在或为空，existingData 默认为空，直接追加

	// 对历史内容再次脱敏，确保升级前写入的明文凭据在下次追加时被清理
	existingData.Output = redact.Redact(existingData.Output)
	existingData.Error = redact.Redact(existingData.Error)

	// 追加新内容
	if newOutput != "" {
		existingData.Output += newOutput
	}
	if newError != "" {
		existingData.Error += newError
	}

	// 写回文件
	data, err := json.MarshalIndent(existingData, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化日志数据失败: %v", err)
	}

	// 原子写入：写入临时文件 -> 重命名
	tempFile := jh.LogPath + ".tmp"
	if err := os.WriteFile(tempFile, data, 0600); err != nil {
		return fmt.Errorf("写入临时日志文件失败: %v", err)
	}

	if err := os.Rename(tempFile, jh.LogPath); err != nil {
		// 尝试清理临时文件
		_ = os.Remove(tempFile)
		return fmt.Errorf("重命名日志文件失败: %v", err)
	}

	return nil
}

// ReadLogFromFile 从文件读取日志
func (jh *JobHistory) ReadLogFromFile() error {
	if jh.LogPath == "" {
		return nil
	}

	// 检查文件是否存在
	if _, err := os.Stat(jh.LogPath); os.IsNotExist(err) {
		jh.Output = ""
		jh.Error = ""
		return nil
	}

	// 读取文件内容
	data, err := os.ReadFile(jh.LogPath)
	if err != nil {
		return fmt.Errorf("读取日志文件失败: %v", err)
	}

	// 处理空文件
	if len(data) == 0 {
		jh.Output = ""
		jh.Error = ""
		return nil
	}

	// 反序列化JSON
	var logData JobLogData
	if err := json.Unmarshal(data, &logData); err != nil {
		// 如果解析失败，将原始内容作为输出，并记录错误
		jh.Output = redact.Redact(string(data))
		jh.Error = fmt.Sprintf("解析日志文件失败(显示原始内容): %v", err)
		return nil
	}

	// 读取时再次脱敏：覆盖升级前写入的历史日志中的明文凭据
	jh.Output = redact.Redact(logData.Output)
	jh.Error = redact.Redact(logData.Error)

	return nil
}
