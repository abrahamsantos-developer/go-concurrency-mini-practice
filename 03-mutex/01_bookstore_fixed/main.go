// FIX del bookstore.
//
// Comparalo con  02-data-races/01_bookstore_race.
// Lo único que cambió: agregamos sync.Mutex y envolvimos
// el check + decrement en Lock/Unlock.
//
// Ahora "check + decrement" es ATÓMICO desde el punto de
// vista de las goroutines — nadie puede meterse en el medio.
//
// Corré:  go run -race ./03-mutex/01_bookstore_fixed
// El detector se queda callado. Solo uno compra el libro.

package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex
	copies := 1
	var wg sync.WaitGroup
	wg.Add(2)

	buy := func(name string) {
		defer wg.Done()
		mu.Lock()
		defer mu.Unlock()
		if copies > 0 {
			copies--
			fmt.Printf("%s compró el libro\n", name)
		} else {
			fmt.Printf("%s: sin stock\n", name)
		}
	}

	go buy("A")
	go buy("B")

	wg.Wait()
	fmt.Println("copias finales:", copies)
}
