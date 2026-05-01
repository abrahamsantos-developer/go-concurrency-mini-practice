// ANTI-PATRÓN: I/O dentro del lock.
//
// La regla de oro: el lock se sostiene EL MENOR TIEMPO POSIBLE.
// Acá vemos el costo de violarla.
//
// Versión MALA: el lock cubre una llamada lenta (simulada).
// Versión BUENA: la llamada lenta queda fuera; el lock solo
// protege el update final del estado.
//
// Corré:  go run ./03-mutex/04_short_sections

package main

import (
	"fmt"
	"sync"
	"time"
)

// "API externa" simulada — 50ms.
func fetchPrice(id int) int {
	time.Sleep(50 * time.Millisecond)
	return 10 + id
}

type StoreBad struct {
	mu     sync.Mutex
	prices map[int]int
}

func (s *StoreBad) Refresh(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.prices[id] = fetchPrice(id) // ← I/O bajo lock 💀
}

type StoreGood struct {
	mu     sync.Mutex
	prices map[int]int
}

func (s *StoreGood) Refresh(id int) {
	p := fetchPrice(id) // I/O afuera ✓
	s.mu.Lock()
	defer s.mu.Unlock()
	s.prices[id] = p
}

func bench(name string, refresh func(int)) {
	var wg sync.WaitGroup
	start := time.Now()
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			refresh(id)
		}(i)
	}
	wg.Wait()
	fmt.Printf("%-6s → %v\n", name, time.Since(start))
}

func main() {
	bad := &StoreBad{prices: map[int]int{}}
	good := &StoreGood{prices: map[int]int{}}

	bench("BAD", bad.Refresh)   // ~500ms — serializado
	bench("GOOD", good.Refresh) // ~50ms — paralelo
}
