// BUG: self-deadlock.
//
// Lockear el mismo mutex dos veces desde la misma goroutine.
// sync.Mutex NO es reentrante. El segundo Lock se cuelga.
//
// Go detecta el caso simple cuando TODAS las goroutines están
// bloqueadas y aborta con:
//   fatal error: all goroutines are asleep - deadlock!
//
// Corré:  go run ./04-patterns/04_self_deadlock

package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex

	mu.Lock()
	fmt.Println("lock 1: OK")

	mu.Lock() // ← se cuelga acá; Go aborta el programa
	fmt.Println("lock 2: nunca llego acá")

	mu.Unlock()
	mu.Unlock()
}
