package secs

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/arloliu/go-secs/hsms"
	"github.com/arloliu/go-secs/hsmsss"
	"github.com/arloliu/go-secs/sml"

	"eap-simulator/broadcast"
	"eap-simulator/models"
)

type EngineStatus string

const (
	StatusStopped  EngineStatus = "stopped"
	StatusStarting EngineStatus = "starting"
	StatusRunning  EngineStatus = "running"
	StatusError    EngineStatus = "error"
)

type EngineConnection struct {
	ID         int
	Engine     *models.Engine
	Connection *hsmsss.Connection
	Session    hsms.Session
	Status     EngineStatus
	Error      error
	Logger     *CommLogger
	ctx        context.Context
	cancel     context.CancelFunc
}

type Manager struct {
	connections map[int]*EngineConnection
	mu          sync.RWMutex
}

var globalManager *Manager
var once sync.Once

func GetManager() *Manager {
	once.Do(func() {
		globalManager = &Manager{
			connections: make(map[int]*EngineConnection),
		}
	})
	return globalManager
}

func (m *Manager) StartEngine(engine *models.Engine) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	conn, exists := m.connections[engine.ID]
	if exists {
		if conn.Status == StatusRunning {
			return fmt.Errorf("engine %d is already running", engine.ID)
		}
	}

	// 创建日志记录器
	logger := NewCommLogger(engine.ID, engine.EngineName)

	conn = &EngineConnection{
		ID:     engine.ID,
		Engine: engine,
		Status: StatusStopped,
		Logger: logger,
	}
	m.connections[engine.ID] = conn

	// 同步启动
	return m.startEngineSync(conn)
}

func (m *Manager) startEngineSync(conn *EngineConnection) error {
	eng := conn.Engine
	ctx, cancel := context.WithCancel(context.Background())

	var opts []hsmsss.ConnOption

	opts = append(opts, hsmsss.WithT3Timeout(time.Duration(eng.T3)*time.Second))

	// 启用流量追踪以记录所有通信报文（包括 linktest）
	opts = append(opts, hsmsss.WithTraceTraffic(true))

	// 使用自定义 logger 捕获 trace 日志
	traceLogger := NewTraceLogger(eng.ID)
	opts = append(opts, hsmsss.WithLogger(traceLogger))

	if eng.Mode == "active" {
		opts = append(opts,
			hsmsss.WithActive(),
			hsmsss.WithHostRole(),
		)
	} else {
		opts = append(opts,
			hsmsss.WithPassive(),
			hsmsss.WithEquipRole(),
			hsmsss.WithT5Timeout(time.Duration(eng.T5)*time.Second),
			hsmsss.WithT6Timeout(time.Duration(eng.T6)*time.Second),
			hsmsss.WithT7Timeout(time.Duration(eng.T7)*time.Second),
			hsmsss.WithT8Timeout(time.Duration(eng.T8)*time.Second),
		)
	}

	connCfg, err := hsmsss.NewConnectionConfig(eng.IP, eng.Port, opts...)
	if err != nil {
		log.Printf("Failed to create HSMS connection config for engine %d: %v", eng.ID, err)
		conn.Status = StatusError
		conn.Error = err
		m.logAndBroadcast(conn.ID, "send", fmt.Sprintf("Connection config error: %v", err))
		broadcast.BroadcastStatus(eng.ID, string(StatusError))
		return err
	}

	hsmsConn, err := hsmsss.NewConnection(ctx, connCfg)
	if err != nil {
		log.Printf("Failed to create HSMS connection for engine %d: %v", eng.ID, err)
		conn.Status = StatusError
		conn.Error = err
		m.logAndBroadcast(conn.ID, "send", fmt.Sprintf("Connection create error: %v", err))
		broadcast.BroadcastStatus(eng.ID, string(StatusError))
		return err
	}

	session := hsmsConn.AddSession(uint16(eng.DeviceID))
	session.AddDataMessageHandler(m.handleMessage)

	err = hsmsConn.Open(true)
	if err != nil {
		log.Printf("Failed to open HSMS connection for engine %d: %v", eng.ID, err)
		conn.Status = StatusError
		conn.Error = err
		m.logAndBroadcast(conn.ID, "send", fmt.Sprintf("Connection open error: %v", err))
		broadcast.BroadcastStatus(eng.ID, string(StatusError))
		hsmsConn.Close()
		return err
	}

	// 保存连接信息
	conn.Connection = hsmsConn
	conn.Session = session
	conn.Status = StatusRunning
	conn.ctx = ctx
	conn.cancel = cancel

	log.Printf("Engine %d (%s) started successfully on port %d", eng.ID, eng.EngineName, eng.Port)
	m.logAndBroadcast(eng.ID, "send", fmt.Sprintf("Engine %s connected to %s:%d", eng.EngineName, eng.IP, eng.Port))

	// 广播状态变更
	broadcast.BroadcastStatus(eng.ID, string(StatusRunning))

	// 启动后台协程保持连接
	go m.keepConnection(conn)

	return nil
}

// keepConnection 保持连接运行
func (m *Manager) keepConnection(conn *EngineConnection) {
	<-conn.ctx.Done()
}

// handleMessage 处理接收到的消息
func (m *Manager) handleMessage(msg *hsms.DataMessage, session hsms.Session) {
	engineID := m.getCurrentEngineID(session)
	content := msg.ToSML()

	log.Printf("Engine %d received SECS message:\n%s", engineID, content)
	m.logAndBroadcast(engineID, "receive", content)
}

// logAndBroadcast 记录日志并广播到WebSocket
func (m *Manager) logAndBroadcast(engineID int, direction string, content string) {
	// 记录到文件
	if logger := GetLogger(engineID); logger != nil {
		if direction == "send" {
			logger.LogSend(content)
		} else {
			logger.LogReceive(content)
		}
	}

	// 广播到WebSocket
	broadcast.BroadcastLog(engineID, direction, content)
}

func (m *Manager) getCurrentEngineID(session hsms.Session) int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for id, conn := range m.connections {
		if conn.Session != nil && conn.Session.ID() == session.ID() {
			return id
		}
	}
	return 0
}

func (m *Manager) StopEngine(engineID int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	conn, exists := m.connections[engineID]
	if !exists {
		return fmt.Errorf("engine %d is not running", engineID)
	}

	// 记录停止日志
	m.logAndBroadcast(engineID, "send", fmt.Sprintf("Engine %s disconnected", conn.Engine.EngineName))

	if conn.Connection != nil {
		conn.Connection.Close()
	}

	// 关闭日志记录器
	if conn.Logger != nil {
		conn.Logger.Close()
	}
	RemoveLogger(engineID)

	conn.Status = StatusStopped
	delete(m.connections, engineID)

	// 广播状态变更
	broadcast.BroadcastStatus(engineID, string(StatusStopped))

	log.Printf("Engine %d stopped", engineID)

	return nil
}

func (m *Manager) GetStatus(engineID int) (EngineStatus, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	conn, exists := m.connections[engineID]
	if !exists {
		return StatusStopped, nil
	}

	return conn.Status, nil
}

func (m *Manager) GetAllStatus() map[int]EngineStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[int]EngineStatus)
	for id, conn := range m.connections {
		result[id] = conn.Status
	}

	return result
}

func (m *Manager) SendSML(engineID int, smlContent string) error {
	m.mu.RLock()
	conn, exists := m.connections[engineID]
	m.mu.RUnlock()

	if !exists || conn.Status != StatusRunning || conn.Session == nil {
		return fmt.Errorf("engine %d is not running", engineID)
	}

	messages, errs := sml.ParseHSMSSlow(smlContent)
	if len(errs) > 0 {
		return fmt.Errorf("SML parse error: %v", errs[0])
	}
	if len(messages) == 0 {
		return fmt.Errorf("no valid message parsed from SML")
	}

	for _, msg := range messages {
		content := msg.ToSML()
		m.logAndBroadcast(engineID, "send", content)

		go func(msg *hsms.DataMessage) {
			reply, err := conn.Session.SendDataMessage(msg.StreamCode(), msg.FunctionCode(), msg.WaitBit(), msg.Item())
			if err != nil {
				m.logAndBroadcast(engineID, "send", fmt.Sprintf("Send error: %v", err))
				return
			}
			if reply != nil {
				m.logAndBroadcast(engineID, "receive", reply.ToSML())
			}
		}(msg)
	}

	return nil
}
