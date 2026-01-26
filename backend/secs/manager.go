package secs

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/arloliu/go-secs/hsms"
	"github.com/arloliu/go-secs/hsmsss"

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

	conn = &EngineConnection{
		ID:     engine.ID,
		Engine: engine,
		Status: StatusStarting,
	}
	m.connections[engine.ID] = conn

	go m.startEngineAsync(conn)

	return nil
}

func (m *Manager) startEngineAsync(conn *EngineConnection) {
	defer func() {
		m.mu.Lock()
		if conn.Error != nil {
			conn.Status = StatusError
		} else if conn.Status == StatusStarting {
			conn.Status = StatusStopped
		}
		m.mu.Unlock()
	}()

	eng := conn.Engine
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var opts []hsmsss.ConnOption

	opts = append(opts, hsmsss.WithT3Timeout(time.Duration(eng.T3)*time.Second))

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
		conn.Error = err
		return
	}

	hsmsConn, err := hsmsss.NewConnection(ctx, connCfg)
	if err != nil {
		log.Printf("Failed to create HSMS connection for engine %d: %v", eng.ID, err)
		conn.Error = err
		return
	}
	defer hsmsConn.Close()

	session := hsmsConn.AddSession(uint16(eng.DeviceID))
	session.AddDataMessageHandler(m.handleMessage)

	err = hsmsConn.Open(true)
	if err != nil {
		log.Printf("Failed to open HSMS connection for engine %d: %v", eng.ID, err)
		conn.Error = err
		return
	}

	m.mu.Lock()
	conn.Connection = hsmsConn
	conn.Session = session
	conn.Status = StatusRunning
	m.mu.Unlock()

	log.Printf("Engine %d (%s) started successfully on port %d", eng.ID, eng.EngineName, eng.Port)

	<-ctx.Done()
}

func (m *Manager) handleMessage(msg *hsms.DataMessage, session hsms.Session) {
	engineID := m.getCurrentEngineID(session)
	log.Printf("Engine %d received SECS message: S%dF%d", engineID, msg.StreamCode(), msg.FunctionCode())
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

	if conn.Connection != nil {
		conn.Connection.Close()
	}

	conn.Status = StatusStopped
	delete(m.connections, engineID)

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
