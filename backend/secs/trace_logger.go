package secs

import (
	"fmt"
	"strings"
	"sync"

	gosecslogger "github.com/arloliu/go-secs/logger"

	"eap-simulator/broadcast"
)

// TraceLogger 实现 logger.Logger 接口，用于捕获所有通信报文
type TraceLogger struct {
	engineID  int
	baseLevel gosecslogger.LogLevel
	mu        sync.Mutex
}

// NewTraceLogger 创建追踪日志记录器
func NewTraceLogger(engineID int) *TraceLogger {
	return &TraceLogger{
		engineID:  engineID,
		baseLevel: gosecslogger.InfoLevel,
	}
}

// TraceInfo 保存解析后的 trace 信息
type TraceInfo struct {
	Raw      string
	ID       string
	MsgType  string
	Stream   string
	Function string
	SML      string
}

// parseTraceInfo 从 keysAndValues 中解析消息信息
func (l *TraceLogger) parseTraceInfo(keysAndValues ...any) *TraceInfo {
	l.mu.Lock()
	defer l.mu.Unlock()

	info := &TraceInfo{}
	for i := 0; i < len(keysAndValues)-1; i += 2 {
		key := fmt.Sprintf("%v", keysAndValues[i])
		value := fmt.Sprintf("%v", keysAndValues[i+1])

		switch key {
		case "raw":
			info.Raw = value
		case "id":
			info.ID = value
		case "type":
			info.MsgType = value
		case "s":
			info.Stream = value
		case "f":
			info.Function = value
		case "sml":
			info.SML = value
		}
	}
	return info
}

// formatRawBytes 格式化原始字节
// 输入: "00 00 00 0A FF FF 00 00 00 05 E2 36 65 A8"
// 输出: "[00 00 00 0A FF FF 00 00 00 05 E2 36 65 A8]"
func formatRawBytes(raw string) string {
	if raw == "" {
		return "[]"
	}
	return "[" + raw + "]"
}

// formatContent 格式化日志内容
func (l *TraceLogger) formatContent(info *TraceInfo, isSend bool) string {
	var sb strings.Builder

	// 消息类型描述
	if info.MsgType == "data.msg" && info.Stream != "" && info.Function != "" {
		// 数据消息: S1F1, S2F33 等 - 多行格式
		rawFormatted := formatRawBytes(info.Raw)
		sb.WriteString(rawFormatted)
		sb.WriteString("\n")
		sb.WriteString(fmt.Sprintf("S%sF%s", info.Stream, info.Function))
		sb.WriteString("\n")
		// SML 内容
		if info.SML != "" {
			sb.WriteString(info.SML)
		}
	} else {
		// 控制消息: linktest.req, select.req 等 - 单行格式，类型在前
		msgType := strings.ToUpper(info.MsgType)
		rawFormatted := formatRawBytes(info.Raw)
		sb.WriteString(fmt.Sprintf("%s %s", msgType, rawFormatted))
	}

	return sb.String()
}
// logTrace 处理 trace 日志并转发到通信日志系统
func (l *TraceLogger) logTrace(msg string, keysAndValues ...any) {
	info := l.parseTraceInfo(keysAndValues...)

	var direction string
	var content string

	if strings.Contains(msg, "trace: send message") {
		direction = "send"
		content = l.formatContent(info, true)
	} else if strings.Contains(msg, "trace: received message") {
		direction = "receive"
		content = l.formatContent(info, false)
	} else {
		return
	}

	// 记录到日志文件
	if commLogger := GetLogger(l.engineID); commLogger != nil {
		if direction == "send" {
			commLogger.LogSend(content)
		} else {
			commLogger.LogReceive(content)
		}
	}

	// 广播到 WebSocket（让前端也能看到 trace 日志）
	broadcast.BroadcastLog(l.engineID, direction, content)
}

// Debug 实现 logger.Logger 接口
func (l *TraceLogger) Debug(msg string, keysAndValues ...any) {
	// 不处理 debug 日志
}

// Info 实现 logger.Logger 接口
func (l *TraceLogger) Info(msg string, keysAndValues ...any) {
	// 处理 trace 日志
	if strings.Contains(msg, "trace:") {
		l.logTrace(msg, keysAndValues...)
	}
}

// Warn 实现 logger.Logger 接口
func (l *TraceLogger) Warn(msg string, keysAndValues ...any) {
	// 可以添加警告日志处理
}

// Error 实现 logger.Logger 接口
func (l *TraceLogger) Error(msg string, keysAndValues ...any) {
	// 可以添加错误日志处理
}

// Fatal 实现 logger.Logger 接口
func (l *TraceLogger) Fatal(msg string, keysAndValues ...any) {
	// 可以添加致命错误日志处理
}

// With 实现 logger.Logger 接口
func (l *TraceLogger) With(keyValues ...any) gosecslogger.Logger {
	return l
}

// Level 实现 logger.Logger 接口
func (l *TraceLogger) Level() gosecslogger.LogLevel {
	return l.baseLevel
}

// SetLevel 实现 logger.Logger 接口
func (l *TraceLogger) SetLevel(level gosecslogger.LogLevel) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.baseLevel = level
}
