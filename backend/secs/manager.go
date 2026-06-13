package secs

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/arloliu/go-secs/hsms"
	"github.com/arloliu/go-secs/hsmsss"
	"github.com/arloliu/go-secs/secs2"
	"github.com/arloliu/go-secs/sml"
	"github.com/dop251/goja"

	"hh_eap_simualator/broadcast"
	"hh_eap_simualator/models"
	"hh_eap_simualator/smlutil"
)

type EngineStatus string

const (
	StatusStopped   EngineStatus = "stopped"
	StatusStarting  EngineStatus = "starting"
	StatusRunning   EngineStatus = "running"
	StatusConnected EngineStatus = "connected"
	StatusError     EngineStatus = "error"
)

func isActive(s EngineStatus) bool { return s == StatusRunning || s == StatusConnected }

type tempHandlerEntry struct {
	ID        int
	MatchSxFy string
	Handler   func(*hsms.DataMessage)
}

type EngineConnection struct {
	ID            int
	Engine        *models.Engine
	Connection    *hsmsss.Connection
	Session       hsms.Session
	Status        EngineStatus
	HSMSConnected bool
	Error         error
	Logger        *CommLogger
	ctx           context.Context
	cancel        context.CancelFunc
	tempHandlers  []tempHandlerEntry
	vars          map[string]string
	varsMu        sync.RWMutex
}

type Manager struct {
	connections          map[int]*EngineConnection
	mu                   sync.RWMutex
	autoReplyService     AutoReplyProcessor
	flowFunctionProvider FlowFunctionProvider
	db                   *sql.DB
}

type AutoReplyProcessor interface {
	ProcessAutoReply(engineID int, msg *hsms.DataMessage) (string, map[string]string, error)
}

type FlowFunctionProvider interface {
	GetByIDs(ids []int) ([]models.FlowFunction, error)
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
	conn, exists := m.connections[engine.ID]
	if exists && isActive(conn.Status) {
		m.mu.Unlock()
		return fmt.Errorf("engine %d is already running", engine.ID)
	}

	logger := NewCommLogger(engine.ID, engine.EngineName)
	conn = &EngineConnection{
		ID:     engine.ID,
		Engine: engine,
		Status: StatusStarting,
		Logger: logger,
	}
	m.connections[engine.ID] = conn
	m.mu.Unlock()

	err := m.startEngineSync(conn)
	if err != nil {
		m.mu.Lock()
		delete(m.connections, engine.ID)
		m.mu.Unlock()
	}
	return err
}

func (m *Manager) StartEngineAsync(engine *models.Engine) error {
	m.mu.Lock()
	conn, exists := m.connections[engine.ID]
	if exists && isActive(conn.Status) {
		m.mu.Unlock()
		return fmt.Errorf("engine %d is already running", engine.ID)
	}

	logger := NewCommLogger(engine.ID, engine.EngineName)
	conn = &EngineConnection{
		ID:     engine.ID,
		Engine: engine,
		Status: StatusStarting,
		Logger: logger,
	}
	m.connections[engine.ID] = conn
	broadcast.BroadcastStatus(engine.ID, string(StatusStarting))
	m.mu.Unlock()

	go func() {
		err := m.startEngineSync(conn)
		if err != nil {
			m.mu.Lock()
			delete(m.connections, engine.ID)
			m.mu.Unlock()
			log.Printf("Engine %d (%s) start failed: %v", engine.ID, engine.EngineName, err)
			broadcast.BroadcastStatus(engine.ID, string(StatusError))
		}
	}()

	return nil
}

func (m *Manager) startEngineSync(conn *EngineConnection) error {
	eng := conn.Engine
	ctx, cancel := context.WithCancel(context.Background())

	var opts []hsmsss.ConnOption

	opts = append(opts, hsmsss.WithT3Timeout(time.Duration(eng.T3)*time.Second))

	// 启用流量追踪以记录所有通信报文（包括 linktest）
	opts = append(opts, hsmsss.WithTraceTraffic(true))

	// 使用自定义 logger 捕获 trace 日志
	traceLogger := NewTraceLogger(eng.ID, eng.EngineName)
	opts = append(opts, hsmsss.WithLogger(traceLogger))

	if eng.ChecklistID != nil && m.db != nil {
		if ann, err := LoadAnnotationsFromDB(m.db, *eng.ChecklistID); err == nil {
			traceLogger.SetAnnotations(ann)
			log.Printf("Engine %d: loaded checklist annotations (checklist_id=%d)", eng.ID, *eng.ChecklistID)
		}
	}

	if eng.Mode == "active" {
		opts = append(opts,
			hsmsss.WithActive(),
			hsmsss.WithHostRole(),
		)
	} else {
		opts = append(opts,
			hsmsss.WithPassive(),
			hsmsss.WithEquipRole(),
			hsmsss.WithAutoLinktest(false),
			hsmsss.WithT5Timeout(time.Duration(eng.T5)*time.Second),
			hsmsss.WithT6Timeout(time.Duration(eng.T6)*time.Second),
			hsmsss.WithT7Timeout(time.Duration(eng.T7)*time.Second),
			hsmsss.WithT8Timeout(time.Duration(eng.T8)*time.Second),
		)
	}

	ip := eng.IP
	if eng.Mode == "passive" && ip == "" {
		ip = "0.0.0.0"
	}

	connCfg, err := hsmsss.NewConnectionConfig(ip, eng.Port, opts...)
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

	engineID := eng.ID
	session.AddConnStateChangeHandler(func(conn hsms.Connection, prevState hsms.ConnState, newState hsms.ConnState) {
		m.mu.Lock()
		connEntry := m.connections[engineID]
		if connEntry != nil {
			connEntry.HSMSConnected = newState == hsms.SelectedState
			if newState == hsms.SelectedState {
				connEntry.Status = StatusConnected
			} else if connEntry.Status == StatusConnected {
				connEntry.Status = StatusRunning
			}
		}
		status := StatusStopped
		if connEntry != nil {
			status = connEntry.Status
		}
		m.mu.Unlock()
		m.logAndBroadcast(engineID, "send", fmt.Sprintf("HSMS state: %s -> %s", prevState.String(), newState.String()))
		broadcast.BroadcastStatus(engineID, string(status))
	})

	session.AddDataMessageHandler(func(msg *hsms.DataMessage, session hsms.Session) {
		m.handleMessage(engineID, msg, session)
	})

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
	// Active mode with waitOpened=true blocks until SelectedState, so it's already connected.
	// Passive mode just starts listening — connection state change handler will update to connected later.
	if eng.Mode == "active" {
		conn.Status = StatusConnected
	} else {
		conn.Status = StatusRunning
	}
	conn.ctx = ctx
	conn.cancel = cancel

	log.Printf("Engine %d (%s) started successfully on port %d", eng.ID, eng.EngineName, eng.Port)
	m.logAndBroadcast(eng.ID, "send", fmt.Sprintf("Engine %s connected to %s:%d", eng.EngineName, eng.IP, eng.Port))

	// 广播状态变更
	broadcast.BroadcastStatus(eng.ID, string(conn.Status))

	// 启动后台协程保持连接
	go m.keepConnection(conn)

	return nil
}

func (m *Manager) SetAutoReplyService(svc AutoReplyProcessor) {
	m.autoReplyService = svc
}

func (m *Manager) SetFlowFunctionProvider(p FlowFunctionProvider) {
	m.flowFunctionProvider = p
}

func (m *Manager) SetDB(db *sql.DB) {
	m.db = db
}

// keepConnection 保持连接运行
func (m *Manager) keepConnection(conn *EngineConnection) {
	<-conn.ctx.Done()
}

func (m *Manager) handleMessage(engineID int, msg *hsms.DataMessage, session hsms.Session) {
	sxFy := fmt.Sprintf("S%dF%d", msg.StreamCode(), msg.FunctionCode())
	log.Printf("Engine %d received SECS message: %s (wait=%v)", engineID, sxFy, msg.WaitBit())

	m.dispatchToTempHandlers(engineID, msg)

	if m.autoReplyService != nil {
		go m.tryAutoReply(engineID, msg, session)
	} else if msg.WaitBit() {
		go m.sendDefaultReply(engineID, msg, session)
	}
}

func (m *Manager) dispatchToTempHandlers(engineID int, msg *hsms.DataMessage) {
	m.mu.RLock()
	conn, exists := m.connections[engineID]
	m.mu.RUnlock()

	if !exists || len(conn.tempHandlers) == 0 {
		return
	}

	m.mu.RLock()
	handlers := make([]tempHandlerEntry, len(conn.tempHandlers))
	copy(handlers, conn.tempHandlers)
	m.mu.RUnlock()

	for _, h := range handlers {
		h.Handler(msg)
	}
}

func (m *Manager) tryAutoReply(engineID int, msg *hsms.DataMessage, session hsms.Session) {
	replySML, vars, err := m.autoReplyService.ProcessAutoReply(engineID, msg)
	if err != nil {
		log.Printf("Auto-reply error for engine %d: %v", engineID, err)
	}

	// Write extracted variables to engine runtime pool
	if len(vars) > 0 {
		for k, v := range vars {
			m.SetEngineVar(engineID, k, v)
		}
	}

	if replySML == "" {
		if msg.WaitBit() {
			m.sendDefaultReply(engineID, msg, session)
		}
		return
	}

	messages, err := sml.ParseHSMS(smlutil.NormalizeCompat(replySML))
	if err != nil || len(messages) == 0 {
		log.Printf("Auto-reply SML parse error for engine %d: %v", engineID, err)
		if msg.WaitBit() {
			m.sendDefaultReply(engineID, msg, session)
		}
		return
	}

	for _, replyMsg := range messages {
		err := session.ReplyDataMessage(msg, replyMsg.Item())
		if err != nil {
			log.Printf("Auto-reply send error for engine %d: %v", engineID, err)
		} else {
			log.Printf("Auto-reply sent S%dF%d for engine %d", msg.StreamCode(), msg.FunctionCode()+1, engineID)
		}
	}
}

func (m *Manager) sendDefaultReply(engineID int, msg *hsms.DataMessage, session hsms.Session) {
	err := session.ReplyDataMessage(msg, nil)
	if err != nil {
		log.Printf("Default reply error for engine %d: %v", engineID, err)
	} else {
		m.logAndBroadcast(engineID, "send",
			fmt.Sprintf("S%dF%d (default reply)", msg.StreamCode(), msg.FunctionCode()+1))
	}
}

// logAndBroadcast 记录日志并广播到WebSocket
func (m *Manager) logAndBroadcast(engineID int, direction string, content string) {
	if logger := GetLogger(engineID); logger != nil {
		if direction == "send" {
			logger.LogSend(content)
		} else {
			logger.LogReceive(content)
		}
	}

	var engineName string
	m.mu.RLock()
	if conn, ok := m.connections[engineID]; ok {
		engineName = conn.Engine.EngineName
	}
	m.mu.RUnlock()

	broadcast.BroadcastLog(engineID, engineName, direction, content)
}

func (m *Manager) StopEngine(engineID int) error {
	m.mu.Lock()

	conn, exists := m.connections[engineID]
	if !exists {
		m.mu.Unlock()
		return fmt.Errorf("engine %d is not running", engineID)
	}

	engineName := conn.Engine.EngineName
	hsmsConn := conn.Connection
	logger := conn.Logger

	// Delete first, then Close(). Close() triggers ConnStateChangeHandler which acquires m.mu,
	// so we must not hold the lock — deadlock otherwise.
	delete(m.connections, engineID)
	m.mu.Unlock()

	m.logAndBroadcast(engineID, "send", fmt.Sprintf("Engine %s disconnected", engineName))

	if hsmsConn != nil {
		hsmsConn.Close()
	}

	if logger != nil {
		logger.Close()
	}
	RemoveLogger(engineID)

	broadcast.BroadcastStatus(engineID, string(StatusStopped))

	log.Printf("Engine %d stopped", engineID)

	return nil
}

func (m *Manager) GetStatus(engineID int) (string, error) {
	status, err := m.GetEngineStatus(engineID)
	if err != nil {
		return "", err
	}
	return string(status), nil
}

func (m *Manager) GetEngineStatus(engineID int) (EngineStatus, error) {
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

type EngineDetailedStatus struct {
	Status        string `json:"status"`
	HSMSConnected bool   `json:"hsmsConnected"`
}

func (m *Manager) GetAllDetailedStatus() map[int]EngineDetailedStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[int]EngineDetailedStatus)
	for id, conn := range m.connections {
		result[id] = EngineDetailedStatus{
			Status:        string(conn.Status),
			HSMSConnected: conn.HSMSConnected,
		}
	}

	return result
}

func replaceVariables(template string, vars map[string]string) string {
	result := template
	for name, value := range vars {
		result = strings.ReplaceAll(result, "{"+name+"}", value)
	}
	return result
}

func (m *Manager) SendSML(engineID int, smlContent string, userVars map[string]string) error {
	m.mu.RLock()
	conn, exists := m.connections[engineID]
	m.mu.RUnlock()

	if !exists || !isActive(conn.Status) || conn.Session == nil {
		return fmt.Errorf("engine %d is not running", engineID)
	}

	// Merge runtime vars + user vars (user vars override)
	mergedVars := make(map[string]string)
	conn.varsMu.RLock()
	for k, v := range conn.vars {
		mergedVars[k] = v
	}
	conn.varsMu.RUnlock()
	for k, v := range userVars {
		mergedVars[k] = v
	}

	if len(mergedVars) > 0 {
		smlContent = replaceVariables(smlContent, mergedVars)
	}

	messages, err := sml.ParseHSMS(smlutil.NormalizeCompat(smlContent))
	if err != nil {
		return fmt.Errorf("SML parse error: %v", err)
	}
	if len(messages) == 0 {
		return fmt.Errorf("no valid message parsed from SML")
	}

	for _, msg := range messages {
		go func(msg *hsms.DataMessage) {
			_, err := conn.Session.SendDataMessage(msg.StreamCode(), msg.FunctionCode(), msg.WaitBit(), msg.Item())
			if err != nil {
				m.logAndBroadcast(engineID, "send", fmt.Sprintf("Send error: %v", err))
			}
		}(msg)
	}

	return nil
}

func (m *Manager) SetEngineVar(engineID int, key, value string) {
	m.mu.RLock()
	conn, exists := m.connections[engineID]
	m.mu.RUnlock()
	if !exists {
		return
	}

	conn.varsMu.Lock()
	if conn.vars == nil {
		conn.vars = make(map[string]string)
	}
	conn.vars[key] = value
	snapshot := make(map[string]string, len(conn.vars))
	for k, v := range conn.vars {
		snapshot[k] = v
	}
	conn.varsMu.Unlock()

	broadcast.BroadcastVars(engineID, snapshot)
}

func (m *Manager) GetEngineVars(engineID int) map[string]string {
	m.mu.RLock()
	conn, exists := m.connections[engineID]
	m.mu.RUnlock()
	if !exists {
		return nil
	}

	conn.varsMu.RLock()
	snapshot := make(map[string]string, len(conn.vars))
	for k, v := range conn.vars {
		snapshot[k] = v
	}
	conn.varsMu.RUnlock()
	return snapshot
}

func (m *Manager) SendRawMessage(engineID int, msg *hsms.DataMessage) error {
	m.mu.RLock()
	conn, exists := m.connections[engineID]
	m.mu.RUnlock()

	if !exists || !isActive(conn.Status) || conn.Session == nil {
		return fmt.Errorf("engine %d is not running", engineID)
	}

	return conn.Session.SendDataMessageAsync(msg.StreamCode(), msg.FunctionCode(), msg.WaitBit(), msg.Item())
}

func (m *Manager) RegisterTempHandler(engineID int, matchSxFy string, ch chan *hsms.DataMessage) int {
	m.mu.RLock()
	conn, exists := m.connections[engineID]
	m.mu.RUnlock()

	if !exists {
		return -1
	}

	handlerID := int(time.Now().UnixNano())
	handler := func(msg *hsms.DataMessage) {
		sxFy := fmt.Sprintf("S%dF%d", msg.StreamCode(), msg.FunctionCode())
		if sxFy == matchSxFy {
			select {
			case ch <- msg:
			default:
			}
		}
	}

	m.mu.Lock()
	if conn.tempHandlers == nil {
		conn.tempHandlers = make([]tempHandlerEntry, 0)
	}
	conn.tempHandlers = append(conn.tempHandlers, tempHandlerEntry{
		ID: handlerID, MatchSxFy: matchSxFy, Handler: handler,
	})
	m.mu.Unlock()

	return handlerID
}

func (m *Manager) UnregisterTempHandler(engineID int, handlerID int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	conn, exists := m.connections[engineID]
	if !exists {
		return
	}
	for i, h := range conn.tempHandlers {
		if h.ID == handlerID {
			conn.tempHandlers = append(conn.tempHandlers[:i], conn.tempHandlers[i+1:]...)
			break
		}
	}
}

func (m *Manager) GetConnection(engineID int) (*EngineConnection, error) {
	m.mu.RLock()
	conn, exists := m.connections[engineID]
	m.mu.RUnlock()
	if !exists || !isActive(conn.Status) {
		return nil, fmt.Errorf("engine %d is not running", engineID)
	}
	return conn, nil
}

type flowExec struct {
	flowID          int
	engineID        int
	steps           []models.FlowStep
	stepInterval    int
	curIdx          int
	startIdx        int
	edgeNext        map[int]int
	status          string
	lastRecv        string
	vars            map[string]string
	functionScripts map[int]string
	pendingReceive  *pendingFlowReceive
	cancel          func()
}

type pendingFlowReceive struct {
	stepIdx   int
	matchSxFy string
	ch        chan *hsms.DataMessage
	handlerID int
}

var flowExecs sync.Map

func parseStepEdges(edgesJSON string, stepCount int) map[int]int {
	result := make(map[int]int)
	if edgesJSON == "" {
		return result
	}

	var layout struct {
		Edges []struct {
			Source string `json:"source"`
			Target string `json:"target"`
		} `json:"edges"`
	}
	if err := json.Unmarshal([]byte(edgesJSON), &layout); err != nil {
		return result
	}

	for _, e := range layout.Edges {
		srcIdx := stepIdToIndex(e.Source)
		tgtIdx := stepIdToIndex(e.Target)
		if srcIdx >= 0 && srcIdx < stepCount && tgtIdx >= 0 && tgtIdx < stepCount {
			result[srcIdx] = tgtIdx
		}
	}
	return result
}

func stepIdToIndex(id string) int {
	if !strings.HasPrefix(id, "step_") {
		return -1
	}
	n, err := strconv.Atoi(id[5:])
	if err != nil {
		return -1
	}
	return n - 1
}

func collectFunctionIDs(steps []models.FlowStep) []int {
	seen := make(map[int]bool)
	var ids []int
	for _, step := range steps {
		var cfg StepConfig
		if err := json.Unmarshal([]byte(step.Config), &cfg); err != nil {
			continue
		}
		for _, cv := range cfg.ComputedVariables {
			if cv.FunctionID > 0 && !seen[cv.FunctionID] {
				seen[cv.FunctionID] = true
				ids = append(ids, cv.FunctionID)
			}
		}
	}
	return ids
}

func (m *Manager) ExecuteFlow(flowID int, engineID int, steps []models.FlowStep, stepInterval int, edgesJSON string, startIdx int, initialVariables map[string]string, onDone func()) {
	ctx, cancel := context.WithCancel(context.Background())

	functionScripts := make(map[int]string)

	if m.flowFunctionProvider != nil {
		funcIDs := collectFunctionIDs(steps)
		if len(funcIDs) > 0 {
			funcs, err := m.flowFunctionProvider.GetByIDs(funcIDs)
			if err == nil {
				for _, f := range funcs {
					if f.ScriptJs != "" {
						functionScripts[f.ID] = f.ScriptJs
					} else {
						functionScripts[f.ID] = f.Script
					}
				}
			}
		}
	}

	vars := make(map[string]string, len(initialVariables))
	for name, value := range initialVariables {
		vars[name] = value
	}

	exec := &flowExec{
		flowID:          flowID,
		engineID:        engineID,
		steps:           steps,
		stepInterval:    stepInterval,
		curIdx:          startIdx,
		startIdx:        startIdx,
		edgeNext:        parseStepEdges(edgesJSON, len(steps)),
		status:          "running",
		vars:            vars,
		functionScripts: functionScripts,
		cancel:          cancel,
	}
	flowExecs.Store(flowID, exec)

	go func() {
		defer func() {
			exec.status = "completed"
			m.broadcastFlowStatus(exec)
			time.AfterFunc(3*time.Second, func() {
				flowExecs.Delete(flowID)
				onDone()
			})
		}()

		for exec.curIdx < len(exec.steps) {
			select {
			case <-ctx.Done():
				exec.status = "stopped"
				m.broadcastFlowStatus(exec)
				return
			default:
			}

			step := exec.steps[exec.curIdx]
			m.logAndBroadcast(engineID, "send",
				fmt.Sprintf("[Flow:%d] Step %d/%d: %s (%s)", flowID, exec.curIdx+1, len(exec.steps), step.Name, step.Type))

			m.broadcastFlowStatus(exec)

			var cfg StepConfig
			json.Unmarshal([]byte(step.Config), &cfg)
			cfg = exec.applyVars(cfg)

			var err error
			switch step.Type {
			case "send":
				pending := exec.prepareNextReceive(m)
				err = exec.doSend(m, ctx, cfg)
				if err == nil {
					exec.pendingReceive = pending
					exec.advance()
				} else if pending != nil {
					m.UnregisterTempHandler(engineID, pending.handlerID)
				}
			case "receive":
				nextIdx, recvErr := exec.doReceive(m, ctx, cfg, len(exec.steps))
				if recvErr != nil {
					err = recvErr
				} else {
					exec.curIdx = nextIdx
				}
			case "delay":
				ms := cfg.Milliseconds
				if ms <= 0 {
					ms = 1000
				}
				select {
				case <-time.After(time.Duration(ms) * time.Millisecond):
				case <-ctx.Done():
					exec.status = "stopped"
					m.broadcastFlowStatus(exec)
					return
				}
				exec.advance()
			case "function":
				err = exec.doFunction(m, cfg)
				if err == nil {
					exec.advance()
				}
			default:
				err = fmt.Errorf("unknown step type: %s", step.Type)
			}

			if err != nil {
				exec.status = "error"
				m.logAndBroadcast(engineID, "send",
					fmt.Sprintf("[Flow:%d] Step %d FAILED: %v", flowID, exec.curIdx+1, err))
				m.broadcastFlowStatus(exec)
				return
			}

			if exec.stepInterval > 0 && exec.curIdx < len(exec.steps) {
				select {
				case <-time.After(time.Duration(exec.stepInterval) * time.Millisecond):
				case <-ctx.Done():
					exec.status = "stopped"
					m.broadcastFlowStatus(exec)
					return
				}
			}
		}
	}()
}

func (m *Manager) broadcastFlowStatus(exec *flowExec) {
	stepName := ""
	if exec.curIdx < len(exec.steps) {
		stepName = exec.steps[exec.curIdx].Name
	}
	status := &models.FlowRunStatus{
		FlowID:       exec.flowID,
		EngineID:     exec.engineID,
		Status:       exec.status,
		CurrentIdx:   exec.curIdx,
		StartStepIdx: exec.startIdx,
		StepName:     stepName,
	}
	data, _ := json.Marshal(status)
	broadcast.BroadcastFlowStatus(exec.engineID, data)
}

func (m *Manager) CancelFlow(flowID int) {
	if v, ok := flowExecs.Load(flowID); ok {
		v.(*flowExec).cancel()
		flowExecs.Delete(flowID)
	}
}

func (m *Manager) GetFlowStatus(flowID int) *models.FlowRunStatus {
	v, ok := flowExecs.Load(flowID)
	if !ok {
		return &models.FlowRunStatus{FlowID: flowID, Status: "idle"}
	}
	exec := v.(*flowExec)
	stepName := ""
	if exec.curIdx < len(exec.steps) {
		stepName = exec.steps[exec.curIdx].Name
	}
	return &models.FlowRunStatus{
		FlowID:       exec.flowID,
		EngineID:     exec.engineID,
		Status:       exec.status,
		CurrentIdx:   exec.curIdx,
		StartStepIdx: exec.startIdx,
		StepName:     stepName,
	}
}

type MatchRule struct {
	Operator      string `json:"operator"`
	Variable      string `json:"variable"`
	Value         string `json:"value"`
	TargetStepIdx int    `json:"targetStepIdx"`
}

type FlowVariable struct {
	Name      string `json:"name"`
	IndexPath string `json:"indexPath"`
}

type ComputedVariable struct {
	Name       string            `json:"name"`
	FunctionID int               `json:"functionId"`
	Params     map[string]string `json:"params,omitempty"`
}

type StepConfig struct {
	Sml               string             `json:"sml,omitempty"`
	MatchSxFy         string             `json:"matchSxFy,omitempty"`
	Timeout           int                `json:"timeout,omitempty"`
	Milliseconds      int                `json:"milliseconds,omitempty"`
	Rules             []MatchRule        `json:"rules,omitempty"`
	DefaultStepIdx    int                `json:"defaultStepIdx,omitempty"`
	FlowVariables     []FlowVariable     `json:"flowVariables,omitempty"`
	NodeVariables     []FlowVariable     `json:"nodeVariables,omitempty"`
	Script            string             `json:"script,omitempty"`
	ScriptJs          string             `json:"scriptJs,omitempty"`
	ComputedVariables []ComputedVariable `json:"computedVariables,omitempty"`
}

type VariableDef struct {
	Name     string   `json:"name"`
	Function string   `json:"function"`
	Params   []string `json:"params"`
}

func (e *flowExec) advance() {
	if next, ok := e.nextStepIndex(); ok {
		e.curIdx = next
	} else {
		e.curIdx = len(e.steps)
	}
}

func (e *flowExec) nextStepIndex() (int, bool) {
	next, ok := e.edgeNext[e.curIdx]
	return next, ok
}

func (e *flowExec) prepareNextReceive(m *Manager) *pendingFlowReceive {
	nextIdx, ok := e.nextStepIndex()
	if !ok || nextIdx < 0 || nextIdx >= len(e.steps) || e.steps[nextIdx].Type != "receive" {
		return nil
	}

	var cfg StepConfig
	if err := json.Unmarshal([]byte(e.steps[nextIdx].Config), &cfg); err != nil {
		return nil
	}
	cfg = e.applyVars(cfg)
	if cfg.MatchSxFy == "" {
		return nil
	}

	ch := make(chan *hsms.DataMessage, 1)
	handlerID := m.RegisterTempHandler(e.engineID, cfg.MatchSxFy, ch)
	if handlerID < 0 {
		return nil
	}

	return &pendingFlowReceive{
		stepIdx:   nextIdx,
		matchSxFy: cfg.MatchSxFy,
		ch:        ch,
		handlerID: handlerID,
	}
}

func (e *flowExec) doFunction(m *Manager, cfg StepConfig) error {
	if cfg.Script == "" {
		return nil
	}

	vm := goja.New()

	varsMap := vm.NewObject()
	for k, v := range e.vars {
		varsMap.Set(k, v)
	}
	vm.Set("vars", varsMap)

	logEntries := make([]string, 0)
	vm.Set("GoUtils", map[string]any{
		"parseLastRecv": func(call goja.FunctionCall) goja.Value {
			if len(call.Arguments) < 1 {
				return goja.Undefined()
			}
			path, ok := call.Arguments[0].Export().(string)
			if !ok {
				return goja.Undefined()
			}
			node := e.getNodeByPath(path)
			if node == nil {
				return goja.Null()
			}
			return vm.ToValue(node)
		},
		"getContext": func(call goja.FunctionCall) goja.Value {
			info := map[string]any{
				"sxFy":    "",
				"summary": "",
				"raw":     e.lastRecv,
				"node":    nil,
			}
			if e.lastRecv != "" {
				msgs, errs := sml.ParseHSMSSlow(e.lastRecv)
				if len(errs) == 0 && len(msgs) > 0 {
					msg := msgs[0]
					info["sxFy"] = fmt.Sprintf("S%dF%d", msg.StreamCode(), msg.FunctionCode())
					summary := e.lastRecv
					if len(summary) > 200 {
						summary = summary[:200] + "..."
					}
					info["summary"] = summary
					info["node"] = e.getNodeByPath("")
				}
			}
			return vm.ToValue(info)
		},
		"log": func(call goja.FunctionCall) goja.Value {
			parts := make([]string, len(call.Arguments))
			for i, arg := range call.Arguments {
				parts[i] = fmt.Sprintf("%v", arg.Export())
			}
			msg := strings.Join(parts, " ")
			logEntries = append(logEntries, msg)
			return goja.Undefined()
		},
		"formatDate": func(call goja.FunctionCall) goja.Value {
			if len(call.Arguments) < 2 {
				return goja.Undefined()
			}
			var t time.Time
			arg0 := call.Arguments[0].Export()
			switch v := arg0.(type) {
			case int64:
				t = time.Unix(v/1000, (v%1000)*1000000)
			case float64:
				ms := int64(v)
				t = time.Unix(ms/1000, (ms%1000)*1000000)
			case string:
				var err error
				for _, layout := range []string{time.RFC3339, "2006-01-02", "2006-01-02 15:04:05", "2006/01/02", "2006/01/02 15:04:05"} {
					t, err = time.Parse(layout, v)
					if err == nil {
						break
					}
				}
				if err != nil {
					return goja.Undefined()
				}
			default:
				return goja.Undefined()
			}
			template, ok := call.Arguments[1].Export().(string)
			if !ok {
				return goja.Undefined()
			}
			return vm.ToValue(t.Format(jsTemplateToGo(template)))
		},
	})

	scriptToRun := cfg.ScriptJs
	if scriptToRun == "" {
		scriptToRun = cfg.Script
	}
	_, err := vm.RunString(scriptToRun)
	if err != nil {
		return fmt.Errorf("script error: %v", err)
	}

	mainVal := vm.Get("main")
	if mainVal == nil {
		return fmt.Errorf("main function not defined")
	}

	value, err := vm.RunString("main()")
	if err != nil {
		return fmt.Errorf("main() error: %v", err)
	}

	for _, entry := range logEntries {
		m.logAndBroadcast(e.engineID, "send",
			fmt.Sprintf("[Flow:%d] [GoUtils.log] %s", e.flowID, entry))
	}

	result, ok := value.Export().(map[string]any)
	if !ok {
		return nil
	}
	for k, v := range result {
		if s, ok := v.(string); ok {
			e.vars[k] = s
		} else {
			e.vars[k] = fmt.Sprintf("%v", v)
		}
	}
	return nil
}

func (e *flowExec) executeFunctionScript(m *Manager, script string, params map[string]string) (string, error) {
	result, _, err := RunFunctionScript(e.lastRecv, e.vars, script, params)
	return result, err
}

func (e *flowExec) getNodeByPath(indexPath string) map[string]any {
	return GetNodeByPath(e.lastRecv, indexPath)
}

func itemToMap(item secs2.Item) map[string]any {
	result := map[string]any{
		"type":  item.Type(),
		"size":  item.Size(),
		"value": extractItemValue(item),
	}

	if item.IsList() {
		children, err := item.ToList()
		if err == nil {
			childMaps := make([]any, len(children))
			for i, child := range children {
				childMaps[i] = itemToMap(child)
			}
			result["children"] = childMaps
		}
	}

	return result
}

func extractItemValue(item secs2.Item) string {
	if item.IsList() {
		return ""
	}
	val := item.ToSML()
	re := regexp.MustCompile(`^<[A-Z]\d*(\[\d+\])?\s+`)
	val = re.ReplaceAllString(val, "")
	val = strings.TrimSuffix(val, ">")
	val = strings.TrimPrefix(val, `"`)
	val = strings.TrimSuffix(val, `"`)
	return strings.TrimSpace(val)
}

func (e *flowExec) doSend(m *Manager, ctx context.Context, cfg StepConfig) error {
	if cfg.Sml == "" {
		return fmt.Errorf("no SML content")
	}
	smlContent := e.replaceVars(cfg.Sml)
	messages, err := sml.ParseHSMS(smlutil.NormalizeCompat(smlContent))
	if err != nil {
		return fmt.Errorf("SML parse error: %v", err)
	}
	for _, msg := range messages {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if err := m.SendRawMessage(e.engineID, msg); err != nil {
			return err
		}
	}
	return nil
}

func (e *flowExec) doReceive(m *Manager, ctx context.Context, cfg StepConfig, totalSteps int) (int, error) {
	if cfg.MatchSxFy == "" {
		return 0, fmt.Errorf("no matchSxFy")
	}

	ch := make(chan *hsms.DataMessage, 1)
	handlerID := -1
	if e.pendingReceive != nil && e.pendingReceive.stepIdx == e.curIdx && e.pendingReceive.matchSxFy == cfg.MatchSxFy {
		ch = e.pendingReceive.ch
		handlerID = e.pendingReceive.handlerID
		e.pendingReceive = nil
	} else {
		handlerID = m.RegisterTempHandler(e.engineID, cfg.MatchSxFy, ch)
	}
	defer m.UnregisterTempHandler(e.engineID, handlerID)

	timeout := time.Duration(cfg.Timeout) * time.Second
	if timeout == 0 {
		timeout = 120 * time.Second
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case msg := <-ch:
		e.lastRecv = msg.ToSML()
		// The transport trace already records and broadcasts the received
		// message, including checklist annotations where available.
	case <-timer.C:
		return 0, fmt.Errorf("timeout after %ds waiting for %s", cfg.Timeout, cfg.MatchSxFy)
	case <-ctx.Done():
		return 0, ctx.Err()
	}

	nodeVars := e.extractReceiveVariables(cfg)

	for _, cv := range cfg.ComputedVariables {
		if cv.Name == "" || cv.FunctionID == 0 {
			continue
		}
		script, ok := e.functionScripts[cv.FunctionID]
		if !ok || script == "" {
			continue
		}
		result, err := e.executeFunctionScript(m, script, cv.Params)
		if err != nil {
			m.logAndBroadcast(e.engineID, "send",
				fmt.Sprintf("[Flow:%d] Computed var '%s' error: %v", e.flowID, cv.Name, err))
			continue
		}
		if result != "" {
			e.vars[cv.Name] = result
		}
	}

	if len(cfg.Rules) > 0 {
		nextIdx, matched, err := e.nextIdxByRules(cfg, nodeVars, totalSteps)
		if err != nil {
			return 0, err
		}
		if matched {
			return nextIdx, nil
		}
		return 0, fmt.Errorf("no receive rule matched for %s", cfg.MatchSxFy)
	}

	return e.curIdx + 1, nil
}

func (e *flowExec) extractReceiveVariables(cfg StepConfig) map[string]string {
	nodeVars := make(map[string]string)
	for _, v := range cfg.NodeVariables {
		if v.Name != "" {
			nodeVars[v.Name] = extractSMLValue(e.lastRecv, v.IndexPath)
		}
	}

	for _, v := range cfg.FlowVariables {
		if v.Name != "" {
			e.vars[v.Name] = extractSMLValue(e.lastRecv, v.IndexPath)
		}
	}
	return nodeVars
}

func (e *flowExec) nextIdxByRules(cfg StepConfig, nodeVars map[string]string, totalSteps int) (int, bool, error) {
	for _, rule := range cfg.Rules {
		var target string
		if rule.Variable != "" {
			if val, ok := nodeVars[rule.Variable]; ok {
				target = val
			} else if val, ok := e.vars[rule.Variable]; ok {
				target = val
			} else {
				continue
			}
		} else {
			target = e.lastRecv
		}
		matched := ruleMatches(rule.Operator, target, rule.Value)
		if matched {
			if rule.TargetStepIdx < 0 || rule.TargetStepIdx >= totalSteps {
				return 0, false, fmt.Errorf("rule matched but targetStepIdx %d is out of range (0-%d)", rule.TargetStepIdx, totalSteps-1)
			}
			return rule.TargetStepIdx, true, nil
		}
	}

	if cfg.DefaultStepIdx > 0 && cfg.DefaultStepIdx < totalSteps {
		return cfg.DefaultStepIdx, true, nil
	}
	return 0, false, nil
}

func ruleMatches(operator string, target string, expected string) bool {
	target = strings.TrimSpace(target)
	expected = strings.TrimSpace(expected)
	if operator == "equals" || operator == "not_equals" {
		matched := false
		if target == expected {
			matched = true
		} else {
			targetInt, targetErr := parseRuleInt(target)
			expectedInt, expectedErr := parseRuleInt(expected)
			matched = targetErr == nil && expectedErr == nil && targetInt == expectedInt
		}
		return operator == "equals" && matched || operator == "not_equals" && !matched
	}
	return strings.Contains(strings.ToLower(target), strings.ToLower(expected))
}

func parseRuleInt(value string) (int64, error) {
	value = strings.TrimSpace(value)
	value = strings.Trim(value, `"`)
	if strings.HasPrefix(strings.ToLower(value), "0x") {
		return strconv.ParseInt(value[2:], 16, 64)
	}
	if strings.HasPrefix(strings.ToLower(value), "0b") {
		return strconv.ParseInt(value[2:], 2, 64)
	}
	return strconv.ParseInt(value, 10, 64)
}

func (e *flowExec) replaceVars(template string) string {
	result := template
	for name, value := range e.vars {
		result = strings.ReplaceAll(result, "{"+name+"}", value)
	}
	return result
}

func (e *flowExec) applyVars(cfg StepConfig) StepConfig {
	cfg.Sml = e.replaceVars(cfg.Sml)
	cfg.MatchSxFy = e.replaceVars(cfg.MatchSxFy)
	for i := range cfg.Rules {
		cfg.Rules[i].Value = e.replaceVars(cfg.Rules[i].Value)
	}
	return cfg
}

func extractSMLValue(smlText string, indexPath string) string {
	msgs, errs := sml.ParseHSMSSlow(smlText)
	if len(errs) > 0 || len(msgs) == 0 {
		return ""
	}
	msg := msgs[0]

	indices := strings.Split(indexPath, ",")
	indexPathInts := make([]int, 0, len(indices))
	for _, idx := range indices {
		idx = strings.TrimSpace(idx)
		if idx == "" {
			continue
		}
		n, err := strconv.Atoi(idx)
		if err != nil {
			return ""
		}
		indexPathInts = append(indexPathInts, n)
	}

	root := msg.Item()
	if len(indexPathInts) == 0 {
		return formatItemValue(root)
	}
	if len(indexPathInts) == 1 && indexPathInts[0] == 0 && !root.IsList() {
		return formatItemValue(root)
	}

	parentIndices := indexPathInts[:len(indexPathInts)-1]
	lastIdx := indexPathInts[len(indexPathInts)-1]

	var target secs2.Item
	if len(parentIndices) == 0 {
		target = root
	} else {
		var err error
		target, err = root.Get(parentIndices...)
		if err != nil {
			return ""
		}
	}

	items, err := target.ToList()
	if err != nil || lastIdx >= len(items) {
		return ""
	}

	return formatItemValue(items[lastIdx])
}

func formatItemValue(item secs2.Item) string {
	val := item.ToSML()
	re := regexp.MustCompile(`^<[A-Z]\d*(\s*\[\d+\])?\s+`)
	val = re.ReplaceAllString(val, "")
	val = strings.TrimSuffix(val, ">")
	val = strings.TrimPrefix(val, `"`)
	val = strings.TrimSuffix(val, `"`)
	return strings.TrimSpace(val)
}
