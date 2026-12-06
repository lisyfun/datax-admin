package logger

import (
	"datax-admin/config"
	"datax-admin/utils/redact"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

var (
	// 不同级别的日志记录器
	InfoLogger  *log.Logger
	WarnLogger  *log.Logger
	ErrorLogger *log.Logger
	DebugLogger *log.Logger

	logFileMu     sync.Mutex
	activeLogFile *os.File

	rootDirOnce   sync.Once
	cachedRootDir string
)

// Config 日志配置
type Config struct {
	LogPath    string // 日志文件路径
	MaxSize    int    // 单个日志文件最大大小（MB）
	MaxBackups int    // 最大保留的旧日志文件数
	MaxAge     int    // 日志文件保留的最大天数
	Compress   bool   // 是否压缩旧日志文件
}

// Init 初始化日志系统
func Init() error {
	logConfig := config.GlobalConfig.Logger

	// 确保日志目录存在
	if err := os.MkdirAll(logConfig.LogPath, 0750); err != nil {
		return fmt.Errorf("创建日志目录失败: %v", err)
	}

	// 创建日志文件
	logFile, err := os.OpenFile(filepath.Join(logConfig.LogPath, "app.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return fmt.Errorf("打开日志文件失败: %v", err)
	}

	logFileMu.Lock()
	if activeLogFile != nil {
		_ = activeLogFile.Close()
	}
	activeLogFile = logFile
	logFileMu.Unlock()

	// 同时输出到文件和控制台
	multiWriter := io.MultiWriter(os.Stdout, logFile)

	// 初始化不同级别的日志记录器，不设置前缀，在消息中包含级别
	InfoLogger = log.New(multiWriter, "", 0)
	WarnLogger = log.New(multiWriter, "", 0)
	ErrorLogger = log.New(multiWriter, "", 0)
	DebugLogger = log.New(multiWriter, "", 0)

	return nil
}

// Close 关闭当前打开的日志文件句柄（用于优雅停机）
func Close() error {
	logFileMu.Lock()
	defer logFileMu.Unlock()
	if activeLogFile == nil {
		return nil
	}
	err := activeLogFile.Close()
	activeLogFile = nil
	return err
}

// formatLog 格式化日志消息
func formatLog(level, msg string) string {
	// 获取调用者的文件名和行号（跳过 formatLog -> outputLog -> Info/Warn/Error/Debug/Fatal）
	_, file, line, ok := runtime.Caller(3)
	if !ok {
		file = "unknown"
		line = 0
	}

	// 获取项目根目录（go.mod 所在目录）
	rootDir := getRootDir()

	// 将文件路径转换为相对于项目根目录的路径
	if rootDir != "" && strings.HasPrefix(file, rootDir) {
		file = strings.TrimPrefix(file, rootDir)
		file = strings.TrimPrefix(file, "/")
	} else {
		file = filepath.Base(file)
	}

	// 统一脱敏：即使调用方误将口令/Token 写入日志，也不会以明文落盘或输出到 stdout。
	msg = redact.Redact(msg)

	// 格式化日志消息，保持与 Gin 日志格式一致
	return fmt.Sprintf("%s | %+5s | %s:%d | %s",
		time.Now().Format("2006-01-02 15:04:05"),
		level,
		file,
		line,
		msg,
	)
}

// getRootDir 获取项目根目录（使用 sync.Once 缓存，避免每条日志都执行文件系统遍历）
func getRootDir() string {
	rootDirOnce.Do(func() {
		dir, err := os.Getwd()
		if err != nil {
			return
		}

		for {
			if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
				cachedRootDir = dir
				return
			}

			parentDir := filepath.Dir(dir)
			if parentDir == dir {
				return
			}
			dir = parentDir
		}
	})
	return cachedRootDir
}

func outputLog(l *log.Logger, level, format string, v ...any) {
	msg := fmt.Sprintf(format, v...)
	formatted := formatLog(level, msg)
	if l != nil {
		l.Println(formatted)
		return
	}
	log.Println(formatted)
}

// Info 记录信息级别的日志
func Info(format string, v ...any) {
	outputLog(InfoLogger, "INFO", format, v...)
}

// Warn 记录警告级别的日志
func Warn(format string, v ...any) {
	outputLog(WarnLogger, "WARN", format, v...)
}

// Error 记录错误级别的日志
func Error(format string, v ...any) {
	outputLog(ErrorLogger, "ERROR", format, v...)
}

// Debug 记录调试级别的日志
func Debug(format string, v ...any) {
	outputLog(DebugLogger, "DEBUG", format, v...)
}

// Fatal 记录致命错误并退出程序
func Fatal(format string, v ...any) {
	outputLog(ErrorLogger, "FATAL", format, v...)
	os.Exit(1)
}
