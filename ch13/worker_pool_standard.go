package main

import "sync"

type Task struct{}

func (t Task) Execute() {}

func workerPool(tasks chan Task, numWorkers int) {
	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for task := range tasks {
				task.Execute()
			}
		}()
	}
	wg.Wait()
}

func main() {
	tasks := make(chan Task, 100)
	go func() {
		for i := 0; i < 10; i++ {
			tasks <- Task{}
		}
		close(tasks)
	}()
	workerPool(tasks, 3)
}
