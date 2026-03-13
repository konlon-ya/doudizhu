package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// 升级HTTP连接为WebSocket
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 允许所有来源（生产环境需要限制）
	},
}

// Client 表示一个WebSocket客户端
type Client struct {
	ID   string          // 客户端ID
	Conn *websocket.Conn // WebSocket连接
	Send chan []byte     // 发送消息的通道
}

// Hub 管理所有WebSocket连接
type Hub struct {
	Clients    map[string]*Client // 所有连接的客户端
	Register   chan *Client       // 注册新客户端
	Unregister chan *Client       // 注销客户端
	Broadcast  chan []byte        // 广播消息
	mu         sync.RWMutex       // 读写锁
}

// NewHub 创建一个新的Hub
func NewHub() *Hub {
	return &Hub{
		Clients:    make(map[string]*Client),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Broadcast:  make(chan []byte),
	}
}

// Run 启动Hub，处理客户端注册、注销和消息广播
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			// 注册新客户端
			h.mu.Lock()
			h.Clients[client.ID] = client
			h.mu.Unlock()
			log.Printf("客户端 %s 已连接，当前在线: %d", client.ID, len(h.Clients))

		case client := <-h.Unregister:
			// 注销客户端
			h.mu.Lock()
			if _, ok := h.Clients[client.ID]; ok {
				delete(h.Clients, client.ID)
				close(client.Send)
				log.Printf("客户端 %s 已断开，当前在线: %d", client.ID, len(h.Clients))
			}
			h.mu.Unlock()

		case message := <-h.Broadcast:
			// 广播消息给所有客户端
			h.mu.RLock()
			for _, client := range h.Clients {
				select {
				case client.Send <- message:
				default:
					// 发送失败，关闭客户端
					close(client.Send)
					delete(h.Clients, client.ID)
				}
			}
			h.mu.RUnlock()
		}
	}
}

// SendToClient 发送消息给指定客户端
func (h *Hub) SendToClient(clientID string, message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if client, ok := h.Clients[clientID]; ok {
		select {
		case client.Send <- message:
		default:
			log.Printf("发送消息给客户端 %s 失败", clientID)
		}
	}
}

// readPump 从WebSocket读取消息
func (c *Client) readPump(hub *Hub, handler func(*Client, []byte)) {
	defer func() {
		hub.Unregister <- c
		c.Conn.Close()
	}()

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket错误: %v", err)
			}
			break
		}

		// 处理收到的消息
		handler(c, message)
	}
}

// writePump 向WebSocket写入消息
func (c *Client) writePump() {
	defer c.Conn.Close()

	for message := range c.Send {
		err := c.Conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			log.Printf("写入消息失败: %v", err)
			break
		}
	}
}

// HandleWebSocket 处理WebSocket连接
func HandleWebSocket(hub *Hub, handler func(*Client, []byte)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 升级HTTP连接为WebSocket
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("WebSocket升级失败: %v", err)
			return
		}

		// 创建新客户端
		client := &Client{
			ID:   r.URL.Query().Get("id"), // 从URL参数获取客户端ID
			Conn: conn,
			Send: make(chan []byte, 256),
		}

		// 注册客户端
		hub.Register <- client

		// 启动读写协程
		go client.writePump()
		go client.readPump(hub, handler)
	}
}

// Message 表示WebSocket消息格式
type Message struct {
	Type string          `json:"type"` // 消息类型
	Data json.RawMessage `json:"data"` // 消息数据
}

// SendJSON 发送JSON格式的消息
func (c *Client) SendJSON(msgType string, data interface{}) error {
	msg := Message{
		Type: msgType,
		Data: json.RawMessage{},
	}

	dataBytes, err := json.Marshal(data)
	if err != nil {
		return err
	}
	msg.Data = dataBytes

	msgBytes, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	c.Send <- msgBytes
	return nil
}
