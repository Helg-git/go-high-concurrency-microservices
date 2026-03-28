package main
import (
    "unsafe"
)

// 伪代码：接收操作的核心逻辑
func chanrecv(c *hchan, ep unsafe.Pointer, block bool) {
    lock(&c.lock)

    // 优先级1：缓冲区有数据，且 sendq 有等待的发送者
    if c.qcount > 0 && c.recvq.isEmpty() == false {
        // 情况A：从缓冲区取数据，同时让一个等待的发送者入队
    }

    // 优先级2：缓冲区有数据
    if c.qcount > 0 {
        // 从 buf[recvx] 拷贝数据给接收者
        // recvx 前进
    }

    // 优先级3：缓冲区空，但有发送者在等
    if c.qcount == 0 && !c.sendq.isEmpty() {
        // 直接从发送者的 sudog 里拷贝数据
        // 唤醒发送者
    }

    // 优先级4：缓冲区空，也没有发送者 → 阻塞
    unlock(&c.lock)
}

