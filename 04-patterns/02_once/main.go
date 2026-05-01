// PATRÓN: sync.Once — inicialización única, thread-safe.
//
// Llamamos GetDB() desde 50 goroutines. connectDB se imprime UNA VEZ.
//
// Corré:  go run ./04-patterns/02_once

package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type DB struct{ id int64 }

var (
	instance *DB
	once     sync.Once
	calls    int64 // contador para demostrar que connectDB corrió 1 sola vez
)

func connectDB() *DB {
	atomic.AddInt64(&calls, 1)
	fmt.Println("⚡ connectDB() — esto debería imprimirse UNA sola vez")
	return &DB{id: 42}
}

func GetDB() *DB {
	once.Do(func() {
		instance = connectDB()
	})
	return instance
}

func main() {
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			db := GetDB()
			_ = db
		}()
	}
	wg.Wait()
	fmt.Printf("connectDB se llamó %d vez(es)\n", atomic.LoadInt64(&calls))
}
