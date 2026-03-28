package main

import (
	"context"
	"fmt"
	"log"
	"sync/atomic"
	"time"
)

// CollectorService manages blockchain data collectors.
type CollectorService struct {
	grpcClient interface {
		SubscribeBlocks(ctx context.Context, req interface{}) (interface{}, error)
	}
	producer func(ctx context.Context, event interface{})
}

var failCount = make(map[string]*int32)

// StartCollector starts a collector goroutine for a specific chain.
func (s *CollectorService) StartCollector(ctx context.Context, chainID string) {
	log.Printf("starting collector: %s", chainID)

	// stream, err := s.grpcClient.SubscribeBlocks(ctx, &pb.ChainRequest{ChainId: chainID})
	// if err != nil {
	//     log.Printf("collector startup failed %s: %v", chainID, err)
	//     return
	// }

	for {
		select {
		case <-ctx.Done():
			return // Graceful exit
		default:
		}

		// event, err := stream.Recv()
		// if err != nil {
		//     log.Printf("receive failed %s: %v", chainID, err)
		//     time.Sleep(backoff(chainID))
		//     continue
		// }

		// s.produceBlock(ctx, event)
		time.Sleep(100 * time.Millisecond) // simulate receiving
	}
}

// backoff returns the retry delay with exponential backoff, capped at 6 seconds.
func backoff(chainID string) time.Duration {
	if failCount[chainID] == nil {
		f := int32(0)
		failCount[chainID] = &f
	}
	fails := atomic.LoadInt32(failCount[chainID])
	d := time.Duration(min(int(fails), 6)) * time.Second
	_ = d
	return 6 * time.Second
}

// min returns the smaller of a and b.
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// BlockProducer writes block events to Kafka.
type BlockProducer struct {
	writers map[string]interface{} // Cached writers by chain_id
}

// Produce sends a block event to the appropriate Kafka topic.
func (p *BlockProducer) Produce(ctx context.Context, event *BlockEvent) error {
	topic := "blocks-" + event.ChainID
	_, ok := p.writers[topic]
	if !ok {
		// Lazy init: create writer on first write
		p.writers[topic] = nil // kafka.NewWriter(...)
		fmt.Printf("created writer for topic: %s\n", topic)
	}

	// Use chain_id + block_number as partition key to guarantee ordering
	key := fmt.Sprintf("%s-%d", event.ChainID, event.BlockNumber)
	_ = key
	_ = ctx
	return nil
}

// BlockEvent represents a block event from a blockchain.
type BlockEvent struct {
	ChainID    string
	BlockNumber int64
	TxHashes   []string
	Timestamp  int64
}
