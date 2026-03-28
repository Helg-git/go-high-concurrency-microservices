package ch25

import (
	"log"
	"time"

	"github.com/gorilla/websocket"
)

const (
	PingInterval = 30 * time.Second // 每 30 秒发一次 Ping
	PongWait     = 10 * time.Second // 10 秒内没收到 Pong 就判定断线
	WriteWait    = 10 * time.Second // 写操作最多等 10 秒
)

// ReadPump 读协程：阻塞读取消息，收到 Pong 重置读超时
func ReadPump(conn *websocket.Conn) {
	defer conn.Close()

	// 每次收到 Pong 就重置读超时
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(PongWait))
		return nil
	})
	// 初始读超时
	conn.SetReadDeadline(time.Now().Add(PongWait))

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			log.Printf("连接断开: %v", err)
			return
		}
		log.Printf("收到消息: %s", string(msg))
		// 在这里处理业务消息...
	}
}

// WritePump 写协程：定时发送 Ping，通过 channel 接收业务消息
func WritePump(conn *websocket.Conn, msgCh <-chan []byte) {
	ticker := time.NewTicker(PingInterval)
	defer ticker.Stop()

	for {
		select {
		case msg := <-msgCh:
			// 设置写超时，防止阻塞
			conn.SetWriteDeadline(time.Now().Add(WriteWait))
			if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			// 定时发送 Ping 心跳
			conn.SetWriteDeadline(time.Now().Add(WriteWait))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
