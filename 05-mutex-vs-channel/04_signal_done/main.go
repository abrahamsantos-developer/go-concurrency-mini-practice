// PATRÓN: chan struct{} para señalizar.
//
// `struct{}` no ocupa memoria. Es el canal-señal canónico:
// no transportás un valor, transportás "algo pasó".
//
// Mostramos:
//   - close(done) avisa a TODOS los receptores a la vez.
//   - select { ... case <-done: ... } para cancelación cooperativa.
//
// (En código real preferí context.Context para cancelación.
//  Pero ENTENDER el patrón con chan struct{} es la base.)
//
// Corré:  go run ./05-mutex-vs-channel/04_signal_done

package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, done <-chan struct{}, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-done:
			fmt.Printf("worker %d: cancelado, salgo\n", id)
			return
		default:
			fmt.Printf("worker %d: trabajando…\n", id)
			time.Sleep(50 * time.Millisecond)
		}
	}
}

func main() {
	done := make(chan struct{})
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(i, done, &wg)
	}

	time.Sleep(200 * time.Millisecond)
	close(done) // un solo close: todos los selects se desbloquean
	wg.Wait()
	fmt.Println("main: bye")
}
