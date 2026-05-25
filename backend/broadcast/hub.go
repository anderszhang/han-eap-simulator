package broadcast

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// WSMessage WebSocket消息结构
type WSMessage struct {
	Type       string            `json:"type"`           // "log", "status", "vars", etc.
	EngineID   int               `json:"engineId"`       // 引擎ID
	EngineName string            `json:"engineName"`     // 引擎名称
	Timestamp  string            `json:"timestamp"`      // 时间戳
	Direction  string            `json:"direction"`      // "send" or "receive"
	Content    string            `json:"content"`        // 消息内容
	Vars       map[string]string `json:"vars,omitempty"` // 引擎运行时变量
}

// WSClient WebSocket客户端
type WSClient struct {
	EngineID int
	Conn     *websocket.Conn
	Send     chan []byte
}

// WSHub WebSocket连接管理中心
type WSHub struct {
	clients    map[int]map[*WSClient]bool // engineID -> clients
	broadcast  chan *WSMessage
	register   chan *WSClient
	unregister chan *WSClient
	mu         sync.RWMutex
}

// 全局WebSocket Hub
var wsHub = NewWSHub()

// NewWSHub 创建新的WebSocket Hub
func NewWSHub() *WSHub {
	return &WSHub{
		clients:    make(map[int]map[*WSClient]bool),
		broadcast:  make(chan *WSMessage, 256),
		register:   make(chan *WSClient),
		unregister: make(chan *WSClient),
	}
}

// Run 启动Hub
func (h *WSHub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			if h.clients[client.EngineID] == nil {
				h.clients[client.EngineID] = make(map[*WSClient]bool)
			}
			h.clients[client.EngineID][client] = true
			h.mu.Unlock()
			log.Printf("WebSocket client registered for engine %d", client.EngineID)

		case client := <-h.unregister:
			h.mu.Lock()
			if clients, ok := h.clients[client.EngineID]; ok {
				if _, ok := clients[client]; ok {
					delete(clients, client)
					close(client.Send)
					if len(clients) == 0 {
						delete(h.clients, client.EngineID)
					}
				}
			}
			h.mu.Unlock()
			log.Printf("WebSocket client unregistered for engine %d", client.EngineID)

		case message := <-h.broadcast:
			data, err := json.Marshal(message)
			if err != nil {
				log.Printf("Failed to marshal WebSocket message: %v", err)
				continue
			}

			h.mu.RLock()
			if message.Type == "status" || message.Type == "flow_status" {
				// status and flow_status broadcast to ALL clients
				for _, clients := range h.clients {
					for client := range clients {
						select {
						case client.Send <- data:
						default:
							close(client.Send)
							h.mu.Lock()
							delete(h.clients[message.EngineID], client)
							h.mu.Unlock()
						}
					}
				}
			} else {
				// log messages only to clients subscribed to this engine
				clients, ok := h.clients[message.EngineID]
				if ok {
					for client := range clients {
						select {
						case client.Send <- data:
						default:
							close(client.Send)
							h.mu.Lock()
							delete(h.clients[message.EngineID], client)
							h.mu.Unlock()
						}
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

// RegisterClient 注册客户端
func RegisterClient(client *WSClient) {
	wsHub.register <- client
}

// UnregisterClient 注销客户端
func UnregisterClient(client *WSClient) {
	wsHub.unregister <- client
}

// BroadcastLog 广播日志消息到指定引擎的所有客户端
func BroadcastLog(engineID int, engineName, direction, content string) {
	msg := &WSMessage{
		Type:       "log",
		EngineID:   engineID,
		EngineName: engineName,
		Timestamp:  time.Now().Format("2006-01-02 15:04:05.000"),
		Direction:  direction,
		Content:    content,
	}
	wsHub.broadcast <- msg
}

// BroadcastAlarm 广播机台告警消息到指定引擎的所有客户端
func BroadcastAlarm(engineID int, engineName, content string) {
	msg := &WSMessage{
		Type:       "alarm",
		EngineID:   engineID,
		EngineName: engineName,
		Timestamp:  time.Now().Format("2006-01-02 15:04:05.000"),
		Direction:  "receive",
		Content:    content,
	}
	wsHub.broadcast <- msg
}

// BroadcastStatus 广播状态变更
func BroadcastStatus(engineID int, status string) {
	msg := &WSMessage{
		Type:      "status",
		EngineID:  engineID,
		Timestamp: time.Now().Format("2006-01-02 15:04:05.000"),
		Content:   status,
	}
	wsHub.broadcast <- msg
}

// BroadcastFlowStatus 广播Flow执行状态到指定引擎的所有客户端
func BroadcastFlowStatus(engineID int, flowStatus []byte) {
	msg := &WSMessage{
		Type:      "flow_status",
		EngineID:  engineID,
		Timestamp: time.Now().Format("2006-01-02 15:04:05.000"),
		Content:   string(flowStatus),
	}
	wsHub.broadcast <- msg
}

// BroadcastVars 广播引擎运行时变量到该引擎的所有客户端
func BroadcastVars(engineID int, vars map[string]string) {
	msg := &WSMessage{
		Type:      "vars",
		EngineID:  engineID,
		Timestamp: time.Now().Format("2006-01-02 15:04:05.000"),
		Vars:      vars,
	}
	wsHub.broadcast <- msg
}

// StartHub 启动WebSocket Hub
func StartHub() {
	go wsHub.Run()
}

// GetHub 获取全局Hub
func GetHub() *WSHub {
	return wsHub
}
