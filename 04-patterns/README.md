# 04 · Patrones senior

> Cheatsheet: sección **"Senior Patterns"** del HTML.

Los patrones que tenés que reconocer **al ojo** en una entrevista o code review.

## Ejercicios

| # | Carpeta | Tema |
|---|---------|------|
| 01 | [`01_waitgroup/`](./01_waitgroup/) | `sync.WaitGroup` — esperar a N goroutines. |
| 02 | [`02_once/`](./02_once/) | `sync.Once` — inicialización única (singleton). |
| 03 | [`03_closure_bug/`](./03_closure_bug/) | El bug clásico de closure capture en loops. |
| 04 | [`04_self_deadlock/`](./04_self_deadlock/) | Mutex bloqueado dos veces. |
| 05 | [`05_cross_deadlock/`](./05_cross_deadlock/) | Dos mutexes adquiridos en orden inverso. |
| 06 | [`06_atomic_counter/`](./06_atomic_counter/) | `sync/atomic` para counters simples. |

## sync.WaitGroup — la regla

```go
var wg sync.WaitGroup

for _, item := range items {
    wg.Add(1)                    // ANTES del go
    go func(item Item) {
        defer wg.Done()          // SIEMPRE con defer
        process(item)
    }(item)                      // pasá por valor
}
wg.Wait()                        // bloqueá main hasta terminar
```

3 errores típicos:

1. **`wg.Add(1)` adentro de la goroutine** → race entre `Add` y `Wait`.
2. **`wg.Done()` sin `defer`** → si la función paniquea, `Wait` espera para siempre.
3. **No pasar `item` por valor** → todos terminan procesando el último (módulo 03).

## sync.Once — singleton bien hecho

```go
var (
    instance *DB
    once     sync.Once
)

func GetDB() *DB {
    once.Do(func() {
        instance = connectDB()
    })
    return instance
}
```

`Do` ejecuta exactamente **una vez** sin importar cuántas goroutines lo llamen al mismo tiempo. El resto bloquea hasta que el primero termine.

## El bug de closure capture

Antes de Go 1.22 — **bug seguro**:

```go
for i := 0; i < 10; i++ {
    go func() { fmt.Println(i) }()  // imprime 10,10,10,...
}
```

Desde Go 1.22 (loopvar) — el `for` crea un `i` por iteración → ya no rompe.
**PERO**: en una entrevista te lo van a preguntar igual. Y si trabajás con código pre-1.22, lo vas a ver. Aprendelo.

## Deadlocks

```diagram
╭───────╮  espera mu2     ╭───────╮
│   A   │ ──────────────▶ │   B   │
│ tiene │                 │ tiene │
│  mu1  │ ◀────────────── │  mu2  │
╰───────╯  espera mu1     ╰───────╯
```

**Prevención:** SIEMPRE adquirir locks en el **mismo orden** en todo el codebase.

## sync/atomic

Para contadores y flags simples (1 entero), `atomic` es más rápido que un mutex y más seguro que un `int` desnudo.

```go
var n int64
atomic.AddInt64(&n, 1)
v := atomic.LoadInt64(&n)
```

Pero **no** lo uses para estructuras complejas. Ahí volvé a mutex o canales.
