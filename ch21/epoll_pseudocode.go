package ch21

// 伪代码：I/O 多路复用——一个线程管多个连接
// epoll_fd := epoll_create()
// epoll_ctl(epoll_fd, EPOLL_CTL_ADD, conn1, EPOLLIN)
// epoll_ctl(epoll_fd, EPOLL_CTL_ADD, conn2, EPOLLIN)
//
//	for {
//		events := epoll_wait(epoll_fd)
//		for _, ev := range events {
//			data := read(ev.fd)
//			handle(data)
//		}
//	}
