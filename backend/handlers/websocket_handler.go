package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"hh_eap_simualator/broadcast"
)

// WebSocket upgrader
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // 允许所有来源，生产环境应该限制
	},
}

// WebSocketHandler WebSocket处理器
type WebSocketHandler struct{}

// NewWebSocketHandler 创建WebSocket处理器
func NewWebSocketHandler() *WebSocketHandler {
	return &WebSocketHandler{}
}

// HandleEngineWS 处理引擎WebSocket连接
func (h *WebSocketHandler) HandleEngineWS(c *gin.Context) {
	// 获取引擎ID
	engineID := parseEngineID(c.Param("id"))
	if engineID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid engine ID"})
		return
	}

	// 升级HTTP连接为WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("Failed to upgrade WebSocket: %v", err)
		return
	}

	client := &broadcast.WSClient{
		EngineID: engineID,
		Conn:     conn,
		Send:     make(chan []byte, 256),
	}

	broadcast.RegisterClient(client)

	// 启动读写协程
	go writePump(client)
	go readPump(client)
}

// parseEngineID 解析引擎ID
func parseEngineID(idStr string) int {
	var id int
	for _, c := range idStr {
		if c >= '0' && c <= '9' {
			id = id*10 + int(c-'0')
		}
	}
	return id
}

// readPump 读取客户端消息
func readPump(client *broadcast.WSClient) {
	defer func() {
		broadcast.UnregisterClient(client)
		client.Conn.Close()
	}()

	for {
		_, _, err := client.Conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

// writePump 向客户端发送消息
func writePump(client *broadcast.WSClient) {
	defer func() {
		client.Conn.Close()
	}()

	for message := range client.Send {
		if err := client.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
			break
		}
	}
}
