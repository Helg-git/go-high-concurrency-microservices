package main
import (
    "fmt"
    "math/rand"
    "sync"
    "time"
)

type Task struct {
    ID    int
    Data  string
}

func main() {
    const workerCount = 3
    taskCh := make(chan Task, 100)

    var wg sync.WaitGroup

    // 启动消费者（worker）
    for i := 0; i < workerCount; i++ {
        wg.Add(1)
        go worker(i, taskCh, &wg)
    }

    // 模拟生产者发送任务
    go func() {
        for i := 0; i < 20; i++ {
            taskCh <- Task{ID: i, Data: fmt.Sprintf("task-%d", i)}
        }
        close(taskCh) // 单生产者，直接 close
    }()

    wg.Wait()
    fmt.Println("所有任务处理完毕")
}

func worker(id int, ch <-chan Task, wg *sync.WaitGroup) {
    defer wg.Done()
    for task := range ch {
        // 带超时的处理逻辑
        done := make(chan struct{})
        go func() {
            process(task)
            close(done)
        }()

        select {
        case <-done:
            fmt.Printf("worker %d 处理完 task-%d
", id, task.ID)
        case <-time.After(2 * time.Second):
            fmt.Printf("worker %d 处理 task-%d 超时
", id, task.ID)
        }
    }
}

func process(t Task) {
    // 模拟不稳定的处理时间
    time.Sleep(time.Duration(rand.Intn(3000)) * time.Millisecond)
}

