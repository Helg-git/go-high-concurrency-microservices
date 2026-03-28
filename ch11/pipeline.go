package main

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type LogEntry struct {
	Time    string
	Level   string
	Message string
}

func generator(ctx context.Context, lines []string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for _, line := range lines {
			select {
			case out <- line:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func filter(ctx context.Context, in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for line := range in {
			if strings.Contains(line, "ERROR") {
				select {
				case out <- line:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out
}

func extract(ctx context.Context, in <-chan string) <-chan LogEntry {
	out := make(chan LogEntry)
	go func() {
		defer close(out)
		for line := range in {
			parts := strings.SplitN(line, " ", 4)
			if len(parts) >= 4 {
				entry := LogEntry{
					Time:    parts[0] + " " + parts[1],
					Level:   parts[2],
					Message: parts[3],
				}
				select {
				case out <- entry:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	logs := []string{
		"2024-01-01 12:00:00 ERROR database connection timeout",
		"2024-01-01 12:00:01 INFO request processed",
		"2024-01-01 12:00:02 ERROR cache miss rate too high",
	}
	pipeline := extract(ctx, filter(ctx, generator(ctx, logs)))
	for entry := range pipeline {
		fmt.Printf("[%s] %s: %s\n", entry.Time, entry.Level, entry.Message)
	}
}
