// BUG: Bookstore TOCTOU (Time-Of-Check / Time-Of-Use).
//
// Hay 1 sólo libro. A y B intentan comprarlo en paralelo.
// Los dos chequean "if copies > 0" ANTES de que cualquiera
// decremente. Resultado: los dos creen que compraron.
//
// Corré:  go run -race ./02-data-races/01_bookstore_race
// El detector va a gritar DATA RACE.
//
// Sin -race a veces "funciona" — eso es lo peligroso.
// El bug está latente: ocurre 1 de cada N ejecuciones.

package main

import (
	"fmt"
	"sync"
)

func main() {
	copies := 1 // un solo libro
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		if copies > 0 { // READ
			copies-- // WRITE
			fmt.Println("A compró el libro")
		}
	}()

	go func() {
		defer wg.Done()
		if copies > 0 { // READ
			copies-- // WRITE
			fmt.Println("B compró el libro")
		}
	}()

	wg.Wait()
	fmt.Println("copias finales:", copies)
	// Si imprime "-1", overselleamos.
}
