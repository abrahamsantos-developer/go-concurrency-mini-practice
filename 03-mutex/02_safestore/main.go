// PATRÓN: mutex embebido en el struct que protege.
//
// Esto es lo que vas a ver en código real de Go (stdlib, kubernetes,
// docker, etc.). El mutex VIVE al lado de los datos, y todos los
// métodos que tocan los datos siguen el patrón Lock/defer Unlock.
//
// Bonus: errores con `errors.New` por si querés extender.
//
// Corré:  go run -race ./03-mutex/02_safestore

package main

import (
	"errors"
	"fmt"
	"sync"
)

// SafeStore es seguro para uso concurrente.
// Toda mutación pasa por sus métodos.
type SafeStore struct {
	mu     sync.Mutex
	copies map[string]int
}

func NewSafeStore() *SafeStore {
	return &SafeStore{copies: map[string]int{}}
}

func (s *SafeStore) Stock(id string, n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.copies[id] += n
}

func (s *SafeStore) Buy(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.copies[id] <= 0 {
		return errors.New("sin stock")
	}
	s.copies[id]--
	return nil
}

func (s *SafeStore) Available(id string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.copies[id]
}

func main() {
	store := NewSafeStore()
	store.Stock("go-book", 3)

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			if err := store.Buy("go-book"); err != nil {
				fmt.Printf("buyer %d: %v\n", id, err)
				return
			}
			fmt.Printf("buyer %d: 🎉 compró\n", id)
		}(i)
	}
	wg.Wait()

	fmt.Println("queda:", store.Available("go-book"))
}
