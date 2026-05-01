// EJEMPLO: Starvation clásico.
//
// Goroutine B se agrega a la ready queue, pero NUNCA va a correr,
// porque main() nunca se bloquea ni cede el CPU, y cuando main()
// termina el programa muere con todas las demás goroutines.
//
// Corré:  go run ./01-goroutines-scheduler/01_starvation
// Vas a ver SOLO líneas de "A". Nunca "B".

package main

import (
	"fmt"
	//"time"
)

func goroutineB() {
	for i := 0; i < 3; i++ {
		fmt.Println("B", i)
	}
}

func main() {
	//go goroutineB() // B → ready queue, esperando CPU

	// main() corre un loop tight. NUNCA se bloquea.
	// El scheduler no tiene oportunidad de cambiar a B.
	for i := 0; i < 3; i++ {
		go goroutineB() 
		fmt.Println("A", i)
		// time.Sleep(2 * time.Second) // main se bloquea → scheduler puede correr B, alternativa no idiomatica   
	}

	// main() termina aquí.
	// El programa muere. B se queda starved.
}
