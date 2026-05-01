# Ejercicios — Módulo 01

## 1. Romper `02_starvation_fixed`

Sacá la línea `wg.Wait()`. ¿Qué pasa? ¿Por qué B vuelve a starved?

Regla de oro: Add(N) tiene que ser exactamente igual al número de Done() que se van a llamar. Ni más ni menos.

## 2. Probar `runtime.Gosched()`

Modificá `01_starvation/main.go`: dentro del loop de A, agregá `runtime.Gosched()` después del `Println`. ¿Ahora B corre? ¿Por qué?

```go
import "runtime"
// ...
for i := 0; i < 10; i++ {
    fmt.Println("A", i)
    runtime.Gosched() // pedido explícito de yield
}
```

## 3. GOMAXPROCS=1

Forzá un solo CPU lógico. ¿Cambia el comportamiento?

```bash
GOMAXPROCS=1 go run ./01-goroutines-scheduler/04_be_the_scheduler
```

## 4. Predicción → ejecución

Antes de correr `04_be_the_scheduler`, escribí en un papel el orden esperado de output. Comparalo. Repetí 5 veces. Anotá cuántas veces coincidiste.

## 5. Spawn 100k goroutines

Creá un archivo `05_million/main.go` que arranque 100,000 goroutines que solo duerman 1 segundo. ¿Tu máquina aguanta? ¿Cuánta RAM usa? (`/usr/bin/time -v go run …`).

> Esto es imposible con threads OS (~1MB cada uno = 100GB). Con goroutines (~2KB) = ~200MB.
