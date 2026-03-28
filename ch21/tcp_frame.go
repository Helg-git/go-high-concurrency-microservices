package ch21

import (
	"encoding/binary"
	"io"
	"net"
)

// Frame 定义协议：4 字节长度头（大端序）+ 消息体
type Frame struct {
	Length uint32
	Body   []byte
}

// WriteFrame 写入一帧
func WriteFrame(conn net.Conn, body []byte) error {
	header := make([]byte, 4)
	binary.BigEndian.PutUint32(header, uint32(len(body)))
	if _, err := conn.Write(header); err != nil {
		return err
	}
	_, err := conn.Write(body)
	return err
}

// ReadFrame 读取一帧——必须用 io.ReadFull 确保读满指定字节数
func ReadFrame(reader io.Reader) (*Frame, error) {
	header := make([]byte, 4)
	if _, err := io.ReadFull(reader, header); err != nil {
		return nil, err
	}
	length := binary.BigEndian.Uint32(header)
	body := make([]byte, length)
	if _, err := io.ReadFull(reader, body); err != nil {
		return nil, err
	}
	return &Frame{Length: length, Body: body}, nil
}
