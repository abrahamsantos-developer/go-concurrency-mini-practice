// BUG y FIX: closure capture en loops.
//
// Desde Go 1.22 el "bug" se "arregló" cambiando la semántica del for:
// la variable de loop ahora es por iteración. Pero:
//
//   - Lo van a preguntar en entrevistas igual.
//   - Si trabajás en repos pre-1.22 vas a ver el bug.
//   - El patrón "pasá por valor" sigue siendo la mejor disciplina.
//
// Acá demostramos LOS DOS:
//   versionBuggy — captura por referencia (estilo viejo)
//   versionFixed — pasa por valor
//
// Para reproducir el bug viejo, ejecutá con un go.mod que diga
// `go 1.21`. Con go >=1.22, los dos funcionan igual.
//
// Corré:  go run ./04-patterns/03_closure_bug

package main

import (
	"fmt"
	"sync"
)

func versionBuggy() {
	var wg sync.WaitGroup
	results := []int{}
	var mu sync.Mutex

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			results = append(results, i) // ← captura `i` por referencia
			mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println("buggy :", results)
}

func versionFixed() {
	var wg sync.WaitGroup
	results := []int{}
	var mu sync.Mutex

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(i int) { // ← `i` pasa por valor
			defer wg.Done()
			mu.Lock()
			results = append(results, i)
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	fmt.Println("fixed :", results)
}

func main() {
	versionBuggy()
	versionFixed()
}
