// PATRÓN: sync/atomic para contadores simples.
//
// Compará con  02-data-races/02_counter_race.
// Mismo problema, otra solución. Sin mutex, sin race.
//
// Corré:  go run -race ./04-patterns/06_atomic_counter

package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var counter int64
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddInt64(&counter, 1)
		}()
	}
	wg.Wait()

	fmt.Println("counter =", atomic.LoadInt64(&counter))
}
