package main

import (
	"context"
	"golang.org/x/sync/errgroup"
)

func processWithErrgroup(ctx context.Context, urls []string) error {
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(5)
	for _, url := range urls {
		url := url
		g.Go(func() error {
			return fetchURL(ctx, url)
		})
	}
	return g.Wait()
}

func fetchURL(ctx context.Context, url string) error {
	_ = url
	_ = ctx
	return nil
}
