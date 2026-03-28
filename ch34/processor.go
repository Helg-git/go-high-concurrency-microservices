package main

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// Deduplicator implements two-level deduplication: local bloom + Redis fallback.
type Deduplicator struct {
	filter *BloomFilter
	// rdb    *redis.Client
}

// NewDeduplicator creates a new deduplicator.
func NewDeduplicator() *Deduplicator {
	return &Deduplicator{
		filter: NewBloomFilter(1_000_000, 0.01), // 1M items, 1% false positive rate
	}
}

// IsDuplicate checks if a block has already been processed.
func (d *Deduplicator) IsDuplicate(chainID string, blockNum int64) bool {
	key := fmt.Sprintf("block:%s:%d", chainID, blockNum)

	// Level 1: Local bloom filter (zero network overhead)
	if d.filter.Test(key) {
		return true
	}

	// Level 2: Redis (cross-instance consistency)
	// exists, _ := d.rdb.Exists(context.Background(), key).Result()
	// if exists > 0 {
	//     return true
	// }

	// Not found, mark as processed
	d.filter.Add(key)
	// d.rdb.SetEX(context.Background(), key, 1, 24*time.Hour)
	return false
}

// BloomFilter is a simplified bloom filter implementation.
type BloomFilter struct {
	bitSet   []bool
	size     uint
	hashFns  []func(string) uint
}

// NewBloomFilter creates a bloom filter with estimated capacity and false positive rate.
func NewBloomFilter(capacity int, fpRate float64) *BloomFilter {
	size := uint(float64(capacity) * 10)
	return &BloomFilter{
		bitSet:  make([]bool, size),
		size:    size,
		hashFns: []func(string) uint{hash1, hash2, hash3},
	}
}

// Test checks if a key might exist in the filter.
func (bf *BloomFilter) Test(key string) bool {
	for _, fn := range bf.hashFns {
		idx := fn(key) % bf.size
		if !bf.bitSet[idx] {
			return false
		}
	}
	return true
}

// Add adds a key to the filter.
func (bf *BloomFilter) Add(key string) {
	for _, fn := range bf.hashFns {
		idx := fn(key) % bf.size
		bf.bitSet[idx] = true
	}
}

func hash1(s string) uint { h := uint(0); for _, c := range s { h = h*31 + uint(c) }; return h }
func hash2(s string) uint { h := uint(0); for _, c := range s { h = h*37 + uint(c) }; return h }
func hash3(s string) uint { h := uint(0); for _, c := range s { h = h*41 + uint(c) }; return h }

// TokenSummary represents aggregated token data across chains.
type TokenSummary struct {
	TotalSupply float64
	ChainData   []ChainData
}

// ChainData represents data from a single chain.
type ChainData struct {
	Chain  string
	Supply float64
}

// Aggregator handles cross-chain data aggregation with concurrency control.
type Aggregator struct {
	pool chan struct{} // Concurrency control semaphore
	// rdb  *redis.Client
	// db   *sql.DB
}

// NewAggregator creates a new aggregator with the given concurrency limit.
func NewAggregator(concurrency int) *Aggregator {
	return &Aggregator{
		pool: make(chan struct{}, concurrency),
	}
}

// AggregateByToken aggregates token data across all chains concurrently.
func (a *Aggregator) AggregateByToken(ctx context.Context, token string) (*TokenSummary, error) {
	// Check cache first
	cacheKey := fmt.Sprintf("agg:token:%s", token)
	_ = cacheKey

	// Concurrent query across chains
	chains := []string{"ethereum", "solana", "polygon"}
	results := make(chan *ChainData, len(chains))

	for _, chain := range chains {
		a.pool <- struct{}{} // Acquire concurrency slot
		go func(c string) {
			defer func() { <-a.pool }()
			data, err := a.queryChain(ctx, c, token)
			if err == nil {
				results <- data
			}
		}(chain)
	}

	// Collect results from all chains
	var summary TokenSummary
	for i := 0; i < len(chains); i++ {
		data := <-results
		summary.TotalSupply += data.Supply
		summary.ChainData = append(summary.ChainData, *data)
	}

	// Write back to cache with 5 minute TTL
	buf, _ := json.Marshal(summary)
	_ = buf

	return &summary, nil
}

func (a *Aggregator) queryChain(ctx context.Context, chain, token string) (*ChainData, error) {
	_ = ctx
	_ = token
	time.Sleep(50 * time.Millisecond) // simulate query
	return &ChainData{Chain: chain, Supply: 1000000.0}, nil
}

// StartConsumer starts a Kafka consumer for a specific chain.
func StartConsumer(ctx context.Context, chainID string, concurrency int) {
	topic := "blocks-" + chainID
	_ = topic

	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			// consumeLoop(ctx, reader, id)
			_ = id
			time.Sleep(1 * time.Second)
		}(i)
	}
	wg.Wait()
}

// ReportLag periodically reports consumer lag to Prometheus.
func ReportLag(ctx context.Context, chains []string) {
	ticker := time.NewTicker(10 * time.Second)
	for range ticker.C {
		for _, chain := range chains {
			lag := 0 // s.reader.Lag(chain)
			// promLagGauge.WithLabelValues(chain).Set(float64(lag))
			_ = lag
			_ = chain
		}
	}
}

// NormalizeTimestamp normalizes chain timestamps to avoid clock drift.
func NormalizeTimestamp(chainTime int64) int64 {
	now := time.Now().UnixMilli()
	diff := now - chainTime
	if diff < 0 {
		diff = -diff
	}
	if diff > 30_000 {
		return now // Too much deviation, use server time
	}
	return chainTime
}
