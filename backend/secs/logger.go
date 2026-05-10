package secs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// CommLogger 通信日志记录器
type CommLogger struct {
	engineName  string
	logDir      string
	file        *os.File
	rawFile     *os.File
	currentDate string
	mu          sync.Mutex
}

// LogEntry 日志条目
type LogEntry struct {
	Timestamp string `json:"timestamp"`
	Direction string `json:"direction"` // "send" or "receive"
	Content   string `json:"content"`
}

// globalLoggers 全局日志记录器管理
var globalLoggers = struct {
	sync.RWMutex
	loggers map[int]*CommLogger
}{loggers: make(map[int]*CommLogger)}

var LogBaseDir = "logs"

// NewCommLogger 创建通信日志记录器
func NewCommLogger(engineID int, engineName string) *CommLogger {
	logger := &CommLogger{
		engineName: engineName,
		logDir:     filepath.Join(LogBaseDir, engineName),
	}

	globalLoggers.Lock()
	globalLoggers.loggers[engineID] = logger
	globalLoggers.Unlock()

	return logger
}

// getLogFilePath 获取日志文件路径
func (l *CommLogger) getLogFilePath() string {
	date := time.Now().Format("20060102")
	filename := fmt.Sprintf("%s_%s.log", l.engineName, date)
	return filepath.Join(l.logDir, filename)
}

// getRawLogFilePath 获取原始报文日志文件路径
func (l *CommLogger) getRawLogFilePath() string {
	date := time.Now().Format("20060102")
	filename := fmt.Sprintf("%s_%s_raw.log", l.engineName, date)
	return filepath.Join(l.logDir, filename)
}

// openFile 打开日志文件
func (l *CommLogger) openFile() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	currentDate := time.Now().Format("20060102")

	if l.currentDate != currentDate || l.file == nil {
		if l.file != nil {
			l.file.Close()
		}
		if l.rawFile != nil {
			l.rawFile.Close()
		}

		if err := os.MkdirAll(l.logDir, 0755); err != nil {
			return fmt.Errorf("failed to create log directory: %w", err)
		}

		logPath := l.getLogFilePath()
		file, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return fmt.Errorf("failed to open log file: %w", err)
		}
		l.file = file

		rawPath := l.getRawLogFilePath()
		rawF, err := os.OpenFile(rawPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return fmt.Errorf("failed to open raw log file: %w", err)
		}
		l.rawFile = rawF

		l.currentDate = currentDate
	}

	return nil
}

// Log 记录日志
func (l *CommLogger) Log(direction, content string) error {
	if err := l.openFile(); err != nil {
		return err
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	// 使用 ISO 格式时间戳（空格分隔）
	timestamp := time.Now().Format("2006-01-02 15:04:05.000")

	// 方向描述
	var dirLabel string
	if direction == "send" {
		dirLabel = "Send HSMS-SS-Message"
	} else {
		dirLabel = "Receive HSMS-SS-Message"
	}

	// 判断是否为单行格式（控制消息）
	var logLine string
	if strings.Contains(content, "\n") {
		// 多行格式（数据消息）
		logLine = fmt.Sprintf("%s   %s\n%s\n", timestamp, dirLabel, content)
	} else {
		// 单行格式（控制消息），使用多个空格分隔
		logLine = fmt.Sprintf("%s   %s   %s\n", timestamp, dirLabel, content)
	}

	_, err := l.file.WriteString(logLine)
	return err
}

// LogSend 记录发送日志
func (l *CommLogger) LogSend(content string) error {
	return l.Log("send", content)
}

func (l *CommLogger) LogReceive(content string) error {
	return l.Log("receive", content)
}

func (l *CommLogger) LogRaw(direction, rawContent string) error {
	if err := l.openFile(); err != nil {
		return err
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	timestamp := time.Now().Format("2006-01-02 15:04:05.000")
	dirLabel := "Send"
	if direction == "receive" {
		dirLabel = "Receive"
	}
	logLine := fmt.Sprintf("%s   %s   %s\n", timestamp, dirLabel, rawContent)
	_, err := l.rawFile.WriteString(logLine)
	return err
}

// Close 关闭日志文件
func (l *CommLogger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.file != nil {
		l.file.Close()
		l.file = nil
	}
	if l.rawFile != nil {
		l.rawFile.Close()
		l.rawFile = nil
	}
	return nil
}

// GetLogger 获取指定引擎的日志记录器
func GetLogger(engineID int) *CommLogger {
	globalLoggers.RLock()
	defer globalLoggers.RUnlock()
	return globalLoggers.loggers[engineID]
}

// RemoveLogger 移除指定引擎的日志记录器
func RemoveLogger(engineID int) {
	globalLoggers.Lock()
	defer globalLoggers.Unlock()

	if logger, exists := globalLoggers.loggers[engineID]; exists {
		logger.Close()
		delete(globalLoggers.loggers, engineID)
	}
}
