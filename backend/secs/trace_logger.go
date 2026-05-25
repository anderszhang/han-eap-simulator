package secs

import (
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/arloliu/go-secs/hsms"
	gosecslogger "github.com/arloliu/go-secs/logger"

	"hh_eap_simualator/broadcast"
)

// TraceLogger 实现 logger.Logger 接口，用于捕获所有通信报文
type TraceLogger struct {
	engineID    int
	engineName  string
	baseLevel   gosecslogger.LogLevel
	annotations *ChecklistAnnotations
	mu          sync.Mutex
}

// NewTraceLogger 创建追踪日志记录器
func NewTraceLogger(engineID int, engineName string) *TraceLogger {
	return &TraceLogger{
		engineID:   engineID,
		engineName: engineName,
		baseLevel:  gosecslogger.InfoLevel,
	}
}

func (l *TraceLogger) SetAnnotations(ann *ChecklistAnnotations) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.annotations = ann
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

// formatSMLContent formats SML-only content for WebSocket display (no raw hex).
func (l *TraceLogger) formatSMLContent(info *TraceInfo) string {
	var sb strings.Builder

	if info.MsgType == "data.msg" && info.Stream != "" && info.Function != "" {
		sb.WriteString(fmt.Sprintf("S%sF%s", info.Stream, info.Function))
		if hasWaitBit(info.Raw) {
			sb.WriteString(" W")
		}
		sb.WriteString("\n")

		smlBody := info.SML
		if smlBody == "" && info.Raw != "" {
			smlBody = decodeSMLFromRaw(info.Raw)
		} else if smlBody != "" {
			smlBody = addSMLSpacing(smlBody)
		}
		if smlBody != "" {
			sb.WriteString(smlBody)
		}
	} else {
		msgType := strings.ToUpper(info.MsgType)
		sb.WriteString(fmt.Sprintf("%s %s", msgType, formatRawBytes(info.Raw)))
	}

	return sb.String()
}

func (l *TraceLogger) formatReceiveMessageIDPrefix(info *TraceInfo) string {
	if info == nil || info.MsgType != "data.msg" || info.ID == "" {
		return ""
	}
	return fmt.Sprintf("[SB:%s] ", info.ID)
}

func formatAlarmValue(item hsmsItem) string {
	if item == nil {
		return ""
	}

	switch v := item.Values().(type) {
	case string:
		return v
	case []byte:
		parts := make([]string, 0, len(v))
		for _, b := range v {
			parts = append(parts, fmt.Sprintf("0x%02X", b))
		}
		return strings.Join(parts, " ")
	case []uint64:
		parts := make([]string, 0, len(v))
		for _, n := range v {
			parts = append(parts, fmt.Sprintf("%d", n))
		}
		return strings.Join(parts, " ")
	case []int64:
		parts := make([]string, 0, len(v))
		for _, n := range v {
			parts = append(parts, fmt.Sprintf("%d", n))
		}
		return strings.Join(parts, " ")
	default:
		return strings.TrimSpace(item.ToSML())
	}
}

type hsmsItem interface {
	Values() any
	ToSML() string
}

func (l *TraceLogger) formatS5F1Alarm(info *TraceInfo) string {
	if info == nil || info.Stream != "5" || info.Function != "1" || info.Raw == "" {
		return ""
	}

	cleaned := strings.ReplaceAll(info.Raw, " ", "")
	data, err := hex.DecodeString(cleaned)
	if err != nil || len(data) < 14 {
		return ""
	}

	msg, err := hsms.DecodeHSMSMessage(data)
	if err != nil {
		return ""
	}

	dm, ok := msg.(*hsms.DataMessage)
	if !ok || dm.Item() == nil {
		return ""
	}

	items, err := dm.Item().ToList()
	if err != nil || len(items) < 3 {
		return l.formatReceiveMessageIDPrefix(info) + "S5F1 equipment alarm"
	}

	return fmt.Sprintf("%sS5F1 Equipment Alarm: ALCD=%s ALID=%s ALTX=%s",
		l.formatReceiveMessageIDPrefix(info),
		formatAlarmValue(items[0]),
		formatAlarmValue(items[1]),
		formatAlarmValue(items[2]),
	)
}

// formatRawContent formats raw hex content for file logging.
func formatRawContent(info *TraceInfo) string {
	return formatRawBytes(info.Raw)
}

// decodeSMLFromRaw decodes the raw hex string into an SML body string.
func decodeSMLFromRaw(rawHex string) string {
	cleaned := strings.ReplaceAll(rawHex, " ", "")
	data, err := hex.DecodeString(cleaned)
	if err != nil || len(data) < 14 {
		return ""
	}

	msg, err := hsms.DecodeHSMSMessage(data)
	if err != nil {
		return ""
	}

	dm, ok := msg.(*hsms.DataMessage)
	if !ok || dm.Item() == nil {
		return ""
	}

	return addSMLSpacing(dm.Item().ToSML()) + "\n."
}

// addSMLSpacing adds a space between the SML type identifier and the size bracket.
// e.g. "<A[1] '1'>" → "<A [1] '1'>", "<U4[1] 1>" → "<U4 [1] 1>"
func addSMLSpacing(sml string) string {
	// Match type identifiers like A, U1, U2, U4, U8, I1, I2, I4, I8, F4, F8, B, L
	// followed immediately by '[' and insert a space.
	return string(smlTypeBracketRe.ReplaceAll([]byte(sml), []byte("$1 [")))
}

var smlTypeBracketRe = regexp.MustCompile(`(<\w+)(\[)`)

// hasWaitBit checks if the HSMS Wait bit is set in the raw hex string.
// Full HSMS message: bytes 0-3 = length, bytes 4-13 = header.
// Wait bit is header byte 2 (overall byte 6), bit 7.
func hasWaitBit(rawHex string) bool {
	cleaned := strings.ReplaceAll(rawHex, " ", "")
	data, err := hex.DecodeString(cleaned)
	if err != nil || len(data) < 14 {
		return false
	}
	return data[6]&0x80 != 0
}

// logTrace 处理 trace 日志并转发到通信日志系统
func (l *TraceLogger) logTrace(msg string, keysAndValues ...any) {
	info := l.parseTraceInfo(keysAndValues...)

	var direction string

	if strings.Contains(msg, "trace: send message") {
		direction = "send"
	} else if strings.Contains(msg, "trace: received message") {
		direction = "receive"
	} else {
		return
	}

	smlContent := l.formatSMLContent(info)

	if direction == "receive" {
		smlContent = l.formatReceiveMessageIDPrefix(info) + smlContent
	}

	if info.Stream == "6" && info.Function == "11" {
		l.mu.Lock()
		ann := l.annotations
		l.mu.Unlock()
		if ann != nil && info.Raw != "" {
			if annotated := ann.AnnotateS6F11(info.Raw); annotated != "" {
				if direction == "receive" {
					annotated = l.formatReceiveMessageIDPrefix(info) + annotated
				}
				smlContent = annotated
			}
		}
	}

	rawContent := formatRawContent(info)

	if commLogger := GetLogger(l.engineID); commLogger != nil {
		if direction == "send" {
			commLogger.LogSend(smlContent)
		} else {
			commLogger.LogReceive(smlContent)
		}
		commLogger.LogRaw(direction, rawContent)
	}

	broadcast.BroadcastLog(l.engineID, l.engineName, direction, smlContent)
	if direction == "receive" && info.Stream == "5" && info.Function == "1" {
		if alarmContent := l.formatS5F1Alarm(info); alarmContent != "" {
			broadcast.BroadcastAlarm(l.engineID, l.engineName, alarmContent)
		}
	}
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
