package main
import (
    "unsafe"
)

// 伪代码：发送操作的核心逻辑
func chansend(c *hchan, ep unsafe.Pointer, block bool) {
    lock(&c.lock)                    // 加锁

    if c.qcount < c.dataqsiz {       // 队列没满
        // 把数据拷贝到 buf[sendx]
        typedmemmove(c.elemtype, chanbuf(c, c.sendx), ep)
        c.sendx++                    // 发送位置前进
        if c.sendx == c.dataqsiz {
            c.sendx = 0              // 到头了，绕回 0
        }
        c.qcount++                   // 元素计数 +1
        unlock(&c.lock)
        return
    }
    // 队列满了 → 后面讲阻塞逻辑
}

