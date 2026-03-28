package main
import (
    "unsafe"
)

// runtime/chan.go
type hchan struct {
    qcount   uint           // 当前队列中的元素个数
    dataqsiz uint           // 环形数组的大小（make 时的缓冲值）
    buf      unsafe.Pointer // 指向环形数组的指针
    elemsize uint16         // 单个元素的大小（字节）
    closed   uint32         // 是否已关闭
    sendx    uint           // 下一个发送到的位置（数组下标）
    recvx    uint           // 下一个接收的位置（数组下标）
    recvq    waitq          // 等待接收的 goroutine 队列
    sendq    waitq          // 等待发送的 goroutine 队列
    lock     mutex          // 互斥锁，保护所有字段
}

