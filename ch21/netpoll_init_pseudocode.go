package ch21

// Go 用编译时条件编译来选择不同平台下的 netpoller 实现。
// runtime/netpoll_epoll.go（仅 Linux）
// func netpollinit() {
//     epfd = epoll_create1(_EPOLL_CLOEXEC)
// }
//
// runtime/netpoll_kqueue.go（仅 macOS/BSD）
// func netpollinit() {
//     kq = kqueue()
// }
