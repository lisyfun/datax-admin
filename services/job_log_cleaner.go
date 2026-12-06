package services

import (
	"datax-admin/models"
	"datax-admin/utils/logger"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	jobLogCleanBatchSize = 500
	jobLogCleanupHour    = 2
)

// JobLogCleaner 任务日志清理器
type JobLogCleaner struct {
	maxAge   time.Duration // 日志保留时间
	mu       sync.Mutex
	stopChan chan struct{}
}

// NewJobLogCleaner 创建日志清理器
func NewJobLogCleaner(maxAge time.Duration) *JobLogCleaner {
	return &JobLogCleaner{
		maxAge: maxAge,
	}
}

// Stop 停止自动清理后台任务（幂等）
func (c *JobLogCleaner) Stop() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stopChan != nil {
		close(c.stopChan)
		c.stopChan = nil
	}
}

// nextDailyCleanupDelay 计算距离下一次 targetHour:00:00 的等待时间。
func nextDailyCleanupDelay(now time.Time, targetHour int) time.Duration {
	next := time.Date(now.Year(), now.Month(), now.Day(), targetHour, 0, 0, 0, now.Location())
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next.Sub(now)
}

// CleanOldLogs 分批清理过期的日志文件与历史记录
func (c *JobLogCleaner) CleanOldLogs() error {
	logger.Info("开始清理过期的任务日志文件...")

	// 计算过期时间
	expireTime := time.Now().Add(-c.maxAge)

	deletedCount := 0
	errorCount := 0
	var totalRowsDeleted int64

	for {
		var histories []models.JobHistory
		if err := models.DB.Select("id", "log_path").
			Where("created_at < ?", expireTime).
			Order("id ASC").
			Limit(jobLogCleanBatchSize).
			Find(&histories).Error; err != nil {
			return err
		}
		if len(histories) == 0 {
			break
		}

		ids := make([]uint, 0, len(histories))
		for _, history := range histories {
			ids = append(ids, history.ID)
			if history.LogPath == "" {
				continue
			}
			// 复用目录边界校验，避免数据库 log_path 被篡改后误删 logs/jobs 之外的文件
			if err := removeJobLogFile(history.LogPath); err != nil {
				if !os.IsNotExist(err) {
					logger.Info("删除日志文件失败: %s, 错误: %v", history.LogPath, err)
					errorCount++
				}
			} else {
				deletedCount++
			}
		}

		result := models.DB.Where("id IN ?", ids).Delete(&models.JobHistory{})
		if result.Error != nil {
			return result.Error
		}
		totalRowsDeleted += result.RowsAffected

		if len(histories) < jobLogCleanBatchSize {
			break
		}
	}

	logger.Info("日志清理完成: 删除了 %d 个日志文件, %d 条数据库记录, %d 个错误",
		deletedCount, totalRowsDeleted, errorCount)

	return nil
}

// CleanOrphanedLogs 清理孤立的日志文件（数据库中没有对应记录的文件）
func (c *JobLogCleaner) CleanOrphanedLogs() error {
	logger.Info("开始清理孤立的任务日志文件...")

	logDir := filepath.Join("logs", "jobs")

	// 检查日志目录是否存在
	if _, err := os.Stat(logDir); os.IsNotExist(err) {
		logger.Info("日志目录不存在，跳过清理")
		return nil
	}

	// 获取所有日志文件路径
	var dbLogPaths []string
	if err := models.DB.Model(&models.JobHistory{}).
		Where("log_path != ''").
		Pluck("log_path", &dbLogPaths).Error; err != nil {
		return err
	}

	// 创建数据库中存在的文件路径映射（规范化路径避免相对路径写法差异误删）
	dbPathMap := make(map[string]bool, len(dbLogPaths))
	for _, path := range dbLogPaths {
		dbPathMap[filepath.Clean(path)] = true
	}

	deletedCount := 0
	errorCount := 0

	// 遍历日志目录中的所有文件
	err := filepath.Walk(logDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 跳过目录
		if info.IsDir() {
			return nil
		}

		// 检查文件是否在数据库中存在
		if !dbPathMap[filepath.Clean(path)] {
			// 检查文件是否过期（超过7天的孤立文件）
			if time.Since(info.ModTime()) > 7*24*time.Hour {
				if err := removeJobLogFile(path); err != nil {
					logger.Info("删除孤立日志文件失败: %s, 错误: %v", path, err)
					errorCount++
				} else {
					deletedCount++
				}
			}
		}

		return nil
	})

	if err != nil {
		return err
	}

	logger.Info("孤立日志清理完成: 删除了 %d 个孤立文件, %d 个错误", deletedCount, errorCount)

	return nil
}

// StartAutoCleanup 启动自动清理（启动后执行一次，之后每天凌晨2点精确触发）
func (c *JobLogCleaner) StartAutoCleanup() {
	c.mu.Lock()
	if c.stopChan != nil {
		close(c.stopChan)
	}
	stopCh := make(chan struct{})
	c.stopChan = stopCh
	c.mu.Unlock()

	go func() {
		c.runCleanupOnce()

		for {
			delay := nextDailyCleanupDelay(time.Now(), jobLogCleanupHour)
			timer := time.NewTimer(delay)
			select {
			case <-stopCh:
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				return
			case <-timer.C:
				c.runCleanupOnce()
			}
		}
	}()
}

func (c *JobLogCleaner) runCleanupOnce() {
	if err := c.CleanOldLogs(); err != nil {
		logger.Info("自动清理任务日志失败: %v", err)
	}
	if err := c.CleanOrphanedLogs(); err != nil {
		logger.Info("自动清理孤立日志失败: %v", err)
	}
}
