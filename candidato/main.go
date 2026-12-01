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
	// SOLUCIÓN (bloque 3): el map se lee con el lock, porque otra goroutine puede
	// llamar a Set a la vez y, sin él, habría una data race. RLock permite varias
	// lecturas simultáneas, pero ninguna mientras se escribe.
	c.mu.RLock()
	// defer libera el lock al salir de la función. RLock se libera con RUnlock,
	// no con Unlock.
	defer c.mu.RUnlock()

	// ok indica si la clave existe. Comprobar price != 0 no serviría, porque un
	// producto puede costar 0. "return c.prices[sku]" no compila: en un return,
	// la lectura del map solo devuelve un valor.
	price, ok := c.prices[sku]
	return price, ok
}

type FetchFunc func(ctx context.Context, sku string) (int, error)

func LoadPrices(ctx context.Context, cache *PriceCache, skus []string, workers int, fetch FetchFunc) error {
	jobs := make(chan string)
	// Los errores se leen después de wg.Wait(), así que deben caber todos en el
	// buffer: hay uno por producto como máximo. Con "continue", un buffer más
	// pequeño podría llenarse y causar otro deadlock.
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
					// SOLUCIÓN (pregunta 3): antes había un "return" que terminaba el
					// worker. Si terminaban todos y quedaban productos, nadie leía de
					// jobs y "jobs <- sku" se bloqueaba para siempre (deadlock).
					//
					// Con "continue", el worker pasa al siguiente producto y sigue
					// leyendo hasta que se cierra jobs. A cambio, se intentan cargar
					// todos los productos aunque alguno falle. Para parar al primer
					// error, habría que cancelar el contexto y usar un select con
					// ctx.Done() al enviar a jobs.
					continue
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
