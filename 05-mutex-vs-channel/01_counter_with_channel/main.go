// PATRÓN: counter con canal + un único "owner" goroutine.
//
// El truco: NADIE más toca `total`. Solo el owner.
// Todo el mundo manda incrementos por el canal.
// Cero races sin mutex.
//
// Comparalo con:
//   02-data-races/02_counter_race    (roto)
//   04-patterns/06_atomic_counter    (atomic)
//   03-mutex/01_bookstore_fixed      (mutex)
//
// Corré:  go run -race ./05-mutex-vs-channel/01_counter_with_channel

package main

import (
	"fmt"
	"sync"
)

func main() {
	inc := make(chan int)
	done := make(chan int) // total final

	// Owner: el único que toca `total`.
	go func() {
		total := 0
		for d := range inc {
			total += d
		}
		done <- total
	}()

	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			inc <- 1
		}()
	}
	wg.Wait()
	close(inc) // dispara fin del range del owner

	fmt.Println("total =", <-done)
}
