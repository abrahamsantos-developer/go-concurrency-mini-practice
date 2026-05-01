// BUG: Contador concurrente sin protección.
//
// Naïvamente esperás que counter == 1000.
// Casi nunca lo va a ser. Por qué:
//
//   counter++ es 3 ops:  load → add → store
//
// Si dos goroutines leen counter=42 al mismo tiempo,
// las dos suman 1, las dos guardan 43. Perdiste un incremento.
//
// Corré:  go run -race ./02-data-races/02_counter_race

package main

import (
	"fmt"
	"sync"
)

func main() {
	counter := 0
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter++ // ← race
		}()
	}

	wg.Wait()
	fmt.Println("counter =", counter, "(esperabas 1000)")
}
