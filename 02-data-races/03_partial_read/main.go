// BUG: Lecturas SIN escritura aparente — y aún así race.
//
// Mucha gente cree "yo solo LEO desde N goroutines, está OK".
// Falso. Si UNA goroutine escribe y N leen, todas las lecturas
// son carreras. Punto.
//
// Acá un escritor cambia un struct y muchos lectores lo leen.
// El detector va a quejarse.
//
// Corré:  go run -race ./02-data-races/03_partial_read

package main

import (
	"fmt"
	"sync"
	"time"
)

type Config struct {
	Host string
	Port int
}

func main() {
	cfg := Config{Host: "localhost", Port: 8080}
	var wg sync.WaitGroup

	// 1 escritor
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			cfg = Config{Host: "remote", Port: 9090} // ← WRITE
			time.Sleep(time.Microsecond)
		}
	}()

	// 5 lectores
	for r := 0; r < 5; r++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				_ = fmt.Sprintf("%s:%d", cfg.Host, cfg.Port) // ← READ
				time.Sleep(time.Microsecond)
			}
		}(r)
	}

	wg.Wait()
	fmt.Println("hecho")
}
