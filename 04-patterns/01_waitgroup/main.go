// PATRÓN: sync.WaitGroup — esperar N goroutines.
//
// Corré:  go run ./04-patterns/01_waitgroup

package main

import (
	"fmt"
	"sync"
	"time"
)

func process(item int) {
	time.Sleep(50 * time.Millisecond)
	fmt.Printf("procesado: %d\n", item)
}

func main() {
	items := []int{1, 2, 3, 4, 5}
	var wg sync.WaitGroup

	for _, item := range items {
		wg.Add(1) // SIEMPRE antes del go
		go func(item int) {
			defer wg.Done() // SIEMPRE con defer
			process(item)
		}(item) // SIEMPRE pasar por valor
	}

	wg.Wait()
	fmt.Println("todo listo")
}
