package ch21

// SysmonPseudocode runtime/proc.go 中 sysmon 的简化逻辑（伪代码）
// sysmon 是一个独立的、不需要 P 就能运行的线程。
// 它每隔一段时间以非阻塞模式调用 netpoll。
//
//	func sysmon() {
//		for {
//			usleep(100)
//			gp := netpoll(0) // 非阻塞，超时为 0
//			if gp != nil {
//				injectglist(gp)
//			}
//		}
//	}
