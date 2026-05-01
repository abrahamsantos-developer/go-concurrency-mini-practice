// PATRÓN: pipeline.
//
// gen → square → sum
//
// Cada stage es una goroutine. Los datos fluyen por canales.
// Cuando un stage termina, cierra su canal. El siguiente stage
// detecta el cierre con `for v := range ch`.
//
// Corré:  go run ./05-mutex-vs-channel/02_pipeline

package main

import "fmt"

func gen(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- n * n
		}
	}()
	return out
}

func sum(in <-chan int) int {
	total := 0
	for n := range in {
		total += n
	}
	return total
}

func main() {
	pipeline := square(gen(1, 2, 3, 4, 5))
	fmt.Println("sum of squares =", sum(pipeline)) // 1+4+9+16+25 = 55
}
