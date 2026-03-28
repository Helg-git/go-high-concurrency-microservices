package ch25

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

// Upgrader 负责把 HTTP 连接升级为 WebSocket
var Upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// EchoHandler WebSocket Echo 服务——客户端发什么，服务器就回什么
func EchoHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := Upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("升级失败: %v", err)
		return
	}
	defer conn.Close()

	for {
		msgType, msg, err := conn.ReadMessage()
		if err != nil {
			log.Printf("读取结束: %v", err)
			break
		}
		if err := conn.WriteMessage(msgType, msg); err != nil {
			log.Printf("写入失败: %v", err)
			break
		}
	}
}

// WebSocketServer 启动 WebSocket 服务
func WebSocketServer() {
	http.HandleFunc("/echo", EchoHandler)
	log.Println("WebSocket 服务启动在 :8080/echo")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
