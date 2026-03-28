package main

func producer(ch chan int) {
	defer close(ch)
	for i := 0; i < 100; i++ {
		ch <- i
	}
}

func consumer(ch chan int) {
	for v := range ch {
		_ = v
		process(v)
	}
}

func process(v int) { _ = v }
