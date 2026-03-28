package main

// hchanCore shows the simplified core structure of channel internals.
type hchanCore struct {
	buf      unsafe.Pointer // Ring buffer
	dataqsiz uint           // Buffer capacity
	elemsize uint16         // Element size
	closed   uint32         // Whether closed
	recvx    uint           // Receive index
	sendx    uint           // Send index
	recvq    waitq          // Receive wait queue
	sendq    waitq          // Send wait queue
	lock     mutex          // Mutex for thread safety
}

// waitq represents a wait queue for goroutines.
type waitq struct{}

// unsafe is a placeholder for unsafe.Pointer usage.
type unsafe struct{}
type mutex struct{}

// ChannelClosePanic demonstrates that sending to a closed channel panics.
func ChannelClosePanic() {
	ch := make(chan int, 1)
	ch <- 1
	close(ch)

	// This will panic: send on closed channel
	// ch <- 2
}

// ChannelReceiveClosed shows reading from a closed channel is safe.
func ChannelReceiveClosed() {
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	close(ch)

	// Reading from closed channel returns remaining data, then zero values
	v1 := <-ch // 1
	v2 := <-ch // 2
	v3, ok := <-ch // 0, false (channel closed, no more data)

	_, _, _, _ = v1, v2, v3, ok
}

// ProducerConsumer demonstrates the correct close pattern: sender closes.
func ProducerConsumer() {
	ch := make(chan int)

	// Producer: closes after sending
	go func() {
		defer close(ch) // Sender closes after finishing
		for i := 0; i < 5; i++ {
			ch <- i
		}
	}()

	// Consumer: uses range to safely consume
	// for v := range ch { // range auto-exits when channel is closed
	//     fmt.Println(v)
	// }
	_ = ch
}
