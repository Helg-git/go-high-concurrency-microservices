package ch25

import (
	"log"

	"github.com/gorilla/websocket"
)

// Client WebSocket 客户端结构
type Client struct {
	ID   string
	Conn *websocket.Conn
	Send chan []byte // 独立的发送队列
}

// Hub WebSocket 连接管理中心
type Hub struct {
	clients    map[*Client]bool
	register   chan *Client   // 新连接注册
	unregister chan *Client   // 连接注销
	broadcast  chan []byte    // 广播消息
}

// NewHub 创建 Hub 实例
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan []byte),
	}
}

// Run Hub 事件循环，处理三种事件
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			log.Printf("客户端 %s 上线，当前 %d 人", client.ID, len(h.clients))
		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.Send) // 关闭 channel，写协程自动退出
			}
		case msg := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.Send <- msg: // 非阻塞投递
				default:
					// channel 满了，说明客户端处理太慢，踢掉
					log.Printf("客户端发送队列满，踢出")
					close(client.Send)
					delete(h.clients, client)
				}
			}
		}
	}
}

// HandleClient 处理客户端连接
func (h *Hub) HandleClient(conn *websocket.Conn, clientID string) {
	client := &Client{
		ID:   clientID,
		Conn: conn,
		Send: make(chan []byte, 64), // 缓冲 64 条消息
	}
	h.register <- client

	// 写协程：从 Send channel 读消息并发送
	go WritePump(conn, client.Send)

	// 读协程在当前 goroutine 运行
	ReadPump(conn) // 退出后执行注销
	h.unregister <- client
}
