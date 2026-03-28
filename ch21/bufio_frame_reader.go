package ch21

import (
	"bufio"
	"net"
)

// BufioFrameReader 使用 bufio.Reader 缓冲，减少系统调用
func BufioFrameReader(conn net.Conn) {
	reader := bufio.NewReaderSize(conn, 4096)
	for {
		frame, err := ReadFrame(reader)
		if err != nil {
			break
		}
		process(frame)
	}
}

func process(frame *Frame) {
	_ = frame
}
