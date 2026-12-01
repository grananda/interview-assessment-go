package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// PriceCache stores product prices, in cents.
// It is safe for concurrent use.
type PriceCache struct {
	mu     sync.RWMutex
	prices map[string]int
}

func NewPriceCache() *PriceCache {
	return &PriceCache{prices: make(map[string]int)}
}

// Set saves the price of a product.
func (c *PriceCache) Set(sku string, price int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.prices[sku] = price
}

// Get returns the price of a product and whether it is in the cache.
func (c *PriceCache) Get(sku string) (int, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	price, ok := c.prices[sku]
	return price, ok
}

type FetchFunc func(ctx context.Context, sku string) (int, error)

func LoadPrices(ctx context.Context, cache *PriceCache, skus []string, workers int, fetch FetchFunc) error {
	jobs := make(chan string)
	errs := make(chan error, len(skus))
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for sku := range jobs {
				price, err := fetch(ctx, sku)
				if err != nil {
					errs <- fmt.Errorf("fetch %q: %w", sku, err)
					return
				}
				cache.Set(sku, price)
			}
		}()
	}

	for _, sku := range skus {
		jobs <- sku
	}
	close(jobs)

	wg.Wait()
	close(errs)

	return <-errs
}

var ErrNotFound = errors.New("product not found")

// fetchPrice simulates a call to an external service.
func fetchPrice(_ context.Context, sku string) (int, error) {
	prices := map[string]int{"KEYBOARD": 4999, "MOUSE": 1999, "MONITOR": 18900}
	price, ok := prices[sku]
	if !ok {
		return 0, ErrNotFound
	}
	return price, nil
}

func main() {
	cache := NewPriceCache()
	skus := []string{"KEYBOARD", "MOUSE", "MONITOR"}

	if err := LoadPrices(context.Background(), cache, skus, 2, fetchPrice); err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println(cache.Get("MOUSE"))  // Expected: 1999 true
	fmt.Println(cache.Get("TABLET")) // Expected: 0 false
}
