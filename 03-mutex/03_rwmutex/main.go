// COMPARACIÓN: sync.Mutex vs sync.RWMutex en cargas read-heavy.
//
// Simulamos un cache: 100 lectores y 1 escritor ocasional.
// Con Mutex normal, los lectores se serializan (innecesariamente).
// Con RWMutex, los lectores corren en paralelo.
//
// Corré:  go run ./03-mutex/03_rwmutex
// Vas a ver tiempos lado a lado.
//
// (Ojo: este es un micro-benchmark casero, no de prod.
//  Para benchmarks reales, usá testing.B.)

package main

import (
	"fmt"
	"sync"
	"time"
)

type CacheMutex struct {
	mu sync.Mutex
	m  map[string]string
}

func (c *CacheMutex) Get(k string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	// simulamos trabajo de lectura
	time.Sleep(100 * time.Microsecond)
	return c.m[k]
}

type CacheRWMutex struct {
	mu sync.RWMutex
	m  map[string]string
}

func (c *CacheRWMutex) Get(k string) string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	time.Sleep(100 * time.Microsecond)
	return c.m[k]
}

func bench(name string, get func(string) string) {
	var wg sync.WaitGroup
	start := time.Now()
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				_ = get("k")
			}
		}()
	}
	wg.Wait()
	fmt.Printf("%-12s → %v\n", name, time.Since(start))
}

func main() {
	cm := &CacheMutex{m: map[string]string{"k": "v"}}
	crw := &CacheRWMutex{m: map[string]string{"k": "v"}}

	bench("Mutex", cm.Get)
	bench("RWMutex", crw.Get)
}
