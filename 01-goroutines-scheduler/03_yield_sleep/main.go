// CONCEPTO: time.Sleep NO consume CPU. Bloquea la goroutine.
//
// Mucha gente piensa que time.Sleep "spin-loopea". Falso.
// Sleep mueve la goroutine a la cola "blocked" con un timer.
// El scheduler corre OTRA goroutine ready mientras tanto.
// Cuando el timer expira, la goroutine vuelve a "ready".
//
// Corré:  go run ./01-goroutines-scheduler/03_yield_sleep
// Vas a ver A y B intercalados.

package main

import (
	"fmt"
	"sync"
	//"time"
)

func worker(name string, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 3; i++ {
		fmt.Printf("%s tick %d\n", name, i)
		//time.Sleep(50 * time.Millisecond) // ← cede CPU
	}
}

func main() {
	var wg sync.WaitGroup
	wg.Add(2)

	go worker("A", &wg)
	go worker("B", &wg)

	wg.Wait()
	fmt.Println("done")
}
