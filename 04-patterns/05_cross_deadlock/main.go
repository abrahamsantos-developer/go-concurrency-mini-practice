// BUG: cross-deadlock entre dos goroutines y dos mutexes.
//
// A:  Lock(mu1) → Lock(mu2)
// B:  Lock(mu2) → Lock(mu1)
//
// Si el orden se invierte, en algún momento las dos quedan
// esperando lo que la otra tiene. Deadlock.
//
// Prevención canónica:
//   "Definí un orden global de adquisición de locks
//    y respetalo en TODO el codebase."
//
// Corré:  go run ./04-patterns/05_cross_deadlock
// (Si no se cuelga, corré varias veces — depende del scheduling.)

package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var mu1, mu2 sync.Mutex
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		mu1.Lock()
		fmt.Println("A: lock mu1")
		time.Sleep(10 * time.Millisecond) // dejá que B avance
		mu2.Lock()
		fmt.Println("A: lock mu2")
		mu2.Unlock()
		mu1.Unlock()
	}()

	go func() {
		defer wg.Done()
		mu2.Lock()
		fmt.Println("B: lock mu2")
		time.Sleep(10 * time.Millisecond)
		mu1.Lock() // orden inverso → deadlock
		fmt.Println("B: lock mu1")
		mu1.Unlock()
		mu2.Unlock()
	}()

	wg.Wait()
	fmt.Println("nunca llego acá")
}
