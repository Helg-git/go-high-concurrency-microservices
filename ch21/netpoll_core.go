package ch21

import "unsafe"

// pollDesc 每个 fd 对应一个，记录 fd 状态和关联的 Goroutine
type pollDesc struct {
	rg uintptr
	wg uintptr
}

// Netpoll 伪代码：调用 epoll_wait 检查就绪的 fd，找到关联的 G 放回可运行队列
// func netpoll(timeout int64) gList {
//     n := epoll_wait(epfd, events, 128, timeout)
//     var toRun gList
//     for i := 0; i < n; i++ {
//         pd := *(**pollDesc)(unsafe.Pointer(&events[i].data))
//         gp := pd.rg
//         toRun = append(toRun, gp)
//     }
//     return toRun
// }

func UnsafePollDesc() {
	var pd pollDesc
	_ = unsafe.Pointer(&pd)
}
