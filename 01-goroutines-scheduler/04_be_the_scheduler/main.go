// EJERCICIO: "Be the Scheduler".
//
// Antes de correrlo, agarrá papel y lápiz y respondé:
//
//   ¿Qué imprime este programa?
//   ¿En qué orden?
//   ¿Cuántas goroutines existen en cada línea?
//   ¿Cuándo se bloquea main?
//
// Pista: hay 4 goroutines (incluyendo main).
// Las 3 workers compiten por imprimir.
//
// DESPUÉS corré:  go run ./01-goroutines-scheduler/04_be_the_scheduler
// ¿Coincide con tu predicción? Probablemente no.
// Corrélo varias veces — el orden cambia.

package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fmt.Printf("worker %d: empieza\n", id)
			time.Sleep(time.Duration(id) * 10 * time.Millisecond)
			fmt.Printf("worker %d: termina\n", id)
		}(i) // ← OJO con el closure capture (módulo 04)
	}

	fmt.Println("main: spawned 3 workers")
	wg.Wait()
	fmt.Println("main: todos terminaron")
}
