package main

import (
	"context"
	"log"
)

type WorkerPool[T any, R any] struct {
	workers int
	jobs    chan T
	results chan R
	handler func(context.Context, T) (R, error)
}

func NewWorkerPool[T any, R any](
	workers int, bufferSize int,
	handler func(context.Context, T) (R, error),
) *WorkerPool[T, R] {
	return &WorkerPool[T, R]{
		workers: workers,
		jobs:    make(chan T, bufferSize),
		results: make(chan R, bufferSize),
		handler: handler,
	}
}

func (p *WorkerPool[T, R]) Start(ctx context.Context) {
	for i := 0; i < p.workers; i++ {
		go func(id int) {
			for job := range p.jobs {
				select {
				case <-ctx.Done():
					return
				default:
					result, err := p.handler(ctx, job)
					if err != nil {
						log.Printf("worker %d 出错: %v", id, err)
						continue
					}
					p.results <- result
				}
			}
		}(i)
	}
}

func (p *WorkerPool[T, R]) Submit(job T) {
	p.jobs <- job
}

func (p *WorkerPool[T, R]) Close() {
	close(p.jobs)
}
