package ch25

import (
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

// SecureUpgrader 生产环境必须校验 Origin
var SecureUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// 只允许指定域名
		return r.Header.Get("Origin") == "https://your-app.com"
	},
	ReadBufferSize:  1024, // 读缓冲区 1KB
	WriteBufferSize: 1024, // 写缓冲区 1KB
}

// BufferedUpgrader 自定义缓冲区大小的 Upgrader
func BufferedUpgrader() {
	_ = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin:     SecureUpgrader.CheckOrigin,
	}
}

// GracefulClose 发送关闭帧，状态码 1000 表示正常关闭
func GracefulClose(conn *websocket.Conn) {
	conn.WriteControl(
		websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""),
		time.Now().Add(WriteWait),
	)
}
