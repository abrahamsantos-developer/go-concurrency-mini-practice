// PATRÓN: fan-out / fan-in.
//
// 1 productor genera jobs.
// N workers los procesan en paralelo (fan-out).
// 1 colector junta los resultados (fan-in).
//
// Concepto clave: usamos un sync.WaitGroup para saber cuándo
// TODOS los workers terminaron, y recién ahí cerramos el canal
// de resultados. Si lo cerrás antes, panic. Si nunca lo cerrás,
// deadlock en `range`.
//
// Corré:  go run ./05-mutex-vs-channel/03_fanout_fanin

package main

import (
	"fmt"
	"sync"
	"time"
)

type Job struct{ ID int }
type Result struct {
	JobID int
	Value int
}

func worker(id int, jobs <-chan Job, results chan<- Result) {
	for j := range jobs {
		time.Sleep(20 * time.Millisecond) // trabajo pesado simulado
		results <- Result{JobID: j.ID, Value: j.ID * j.ID}
		_ = id
	}
}

func main() {
	jobs := make(chan Job)
	results := make(chan Result)

	// fan-out: 4 workers
	var wg sync.WaitGroup
	const numWorkers = 4
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			worker(id, jobs, results)
		}(w)
	}

	// productor
	go func() {
		for i := 1; i <= 10; i++ {
			jobs <- Job{ID: i}
		}
		close(jobs) // los workers terminan su `range`
	}()

	// closer: cuando todos los workers terminan, cerrá results
	go func() {
		wg.Wait()
		close(results)
	}()

	// fan-in: leer hasta que results se cierre
	for r := range results {
		fmt.Printf("job %d → %d\n", r.JobID, r.Value)
	}
}
