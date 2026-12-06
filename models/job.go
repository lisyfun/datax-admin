package models

import (
	"bytes"
	"datax-admin/utils/redact"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"os"
	"path/filepath"
	"strings"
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
	Status      JobStatus      `gorm:"default:0;index" json:"status"`      // 任务状态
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
	JobID     uint       `json:"job_id" gorm:"index"`
	JobName   string     `json:"job_name" gorm:"-"` // 虚拟字段，不存储到数据库
	Status    int        `json:"status" gorm:"index"` // -1:执行中 0:失败 1:成功
	StartTime time.Time  `json:"start_time" gorm:"index"`
	EndTime   *time.Time `json:"end_time"`                       // 使用指针类型，允许NULL
	Duration  int64      `json:"duration"`                       // 执行时长(毫秒)
	LogPath   string     `json:"log_path" gorm:"size:500;index"` // 日志文件路径
	Output    string     `json:"output" gorm:"-"`                // 执行输出（虚拟字段，从文件读取）
	Error     string     `json:"error" gorm:"-"`                 // 错误信息（虚拟字段，从文件读取）
	CreatedAt time.Time  `json:"created_at" gorm:"index"`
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

// JobLogData 日志数据结构（兼容单 JSON 对象与逐行 NDJSON 追加格式）
type JobLogData struct {
	Output string `json:"output,omitempty"`
	Error  string `json:"error,omitempty"`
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

	// 序列化为单行紧凑 JSON + 换行，既是合法单对象 JSON，又可直接以 O(1) 追加 NDJSON 记录
	data, err := json.Marshal(logData)
	if err != nil {
		return fmt.Errorf("序列化日志数据失败: %v", err)
	}
	data = append(data, '\n')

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
	if jh.ID > 0 && DB != nil {
		if err := DB.Model(jh).Update("log_path", jh.LogPath).Error; err != nil {
			// 记录错误但不返回，避免影响主要流程
			return fmt.Errorf("更新日志路径失败: %v", err)
		}
	}

	return nil
}

// AppendLogToFile 追加日志内容到文件（O(chunk) 追加写 NDJSON，用于实时日志）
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

	if newOutput == "" && newError == "" {
		return nil
	}

	// 确保父目录存在（应对外部清理或自定义 LogPath 场景）
	if dir := filepath.Dir(jh.LogPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0750); err != nil {
			return fmt.Errorf("创建日志目录失败: %v", err)
		}
	}

	chunk := JobLogData{
		Output: newOutput,
		Error:  newError,
	}
	line, err := json.Marshal(chunk)
	if err != nil {
		return fmt.Errorf("序列化日志数据失败: %v", err)
	}
	// 前置换行无害（json.NewDecoder 会跳过空白），可保证紧接旧版无尾部换行的 JSON 也能成行分隔
	buf := make([]byte, 0, len(line)+2)
	buf = append(buf, '\n')
	buf = append(buf, line...)
	buf = append(buf, '\n')

	f, err := os.OpenFile(jh.LogPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return fmt.Errorf("打开日志文件失败: %v", err)
	}
	_, writeErr := f.Write(buf)
	closeErr := f.Close()
	if writeErr != nil {
		return fmt.Errorf("追加写入日志文件失败: %v", writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("关闭日志文件失败: %v", closeErr)
	}

	return nil
}

// ReadLogFromFile 从文件读取日志（兼容旧版单对象 JSON 与新版 NDJSON 追加日志）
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
	if len(bytes.TrimSpace(data)) == 0 {
		jh.Output = ""
		jh.Error = ""
		return nil
	}

	// 使用 json.NewDecoder 顺序解析流式 JSON 对象：
	// - 旧版单对象（含多行缩进格式）可一次性完整解析；
	// - 新版 NDJSON 逐块拼接，且支持旧版对象后追加新版块。
	dec := json.NewDecoder(bytes.NewReader(data))
	var outBuf, errBuf strings.Builder
	decodedCount := 0
	for {
		var chunk JobLogData
		err := dec.Decode(&chunk)
		if err == io.EOF {
			break
		}
		if err != nil {
			if decodedCount == 0 {
				// 首个对象即解析失败，将原始内容作为输出保留
				jh.Output = redact.Redact(string(data))
				jh.Error = fmt.Sprintf("解析日志文件失败(显示原始内容): %v", err)
				return nil
			}
			// 已经成功解析部分分片，保留已读内容并记录解析告警
			errBuf.WriteString(fmt.Sprintf("\n[Warning] 日志文件尾部解析失败: %v\n", err))
			break
		}
		decodedCount++
		if chunk.Output != "" {
			outBuf.WriteString(chunk.Output)
		}
		if chunk.Error != "" {
			errBuf.WriteString(chunk.Error)
		}
	}

	// 读取时再次脱敏：覆盖升级前写入的历史日志中的明文凭据
	jh.Output = redact.Redact(outBuf.String())
	jh.Error = redact.Redact(errBuf.String())

	return nil
}
