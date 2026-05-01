// FIX: cómo evitar la starvation.
//
// Tres herramientas, en orden de "más correcto" a "más hackish":
//
//   1) sync.WaitGroup → "esperá a que B termine antes de salir"
//   2) time.Sleep      → cede el CPU; B tiene chance de correr
//   3) runtime.Gosched → pedido explícito al scheduler de cambiar
//
// Corré:  go run ./01-goroutines-scheduler/02_starvation_fixed

package main

import (
	"fmt"
	"sync"
)

func goroutineB(wg *sync.WaitGroup) {
	defer wg.Done() // siempre, aunque haya panic
	for i := 0; i < 3; i++ {
		fmt.Println("B", i)
	}
}

func main() {
	var wg sync.WaitGroup
	wg.Add(1) // declaramos: "vamos a esperar 1 goroutine"

	go goroutineB(&wg)

	for i := 0; i < 3; i++ {
		fmt.Println("A", i)
	}

	wg.Wait() // BLOQUEA main hasta que wg.Done() se llame.
	// Mientras main está bloqueado, el scheduler corre B.
	fmt.Println("main: B terminó, salgo limpio")
}
