# 05 · Mutex vs Channel

> Cheatsheet: tabla **"Mutex vs Channel — the rule"** + cita de Rob Pike.

## La regla

| Usá Mutex cuando… | Usá Channel cuando… |
|--------------------|----------------------|
| protegés estado compartido **en el mismo lugar** | **transferís ownership** entre goroutines |
| counter, map, struct fields | señalización, pipeline, fan-out / fan-in |
| `RWMutex` para read-heavy | pasar datos a otra goroutine |

> Rob Pike: *"Don't communicate by sharing memory; share memory by communicating."*

## La pregunta interna

Cuando dudes, pregúntate:

> ¿Estoy **protegiendo** un dato que vive en un lugar fijo?  → **Mutex**
>
> ¿Estoy **pasando** un dato de una goroutine a otra?      → **Channel**

## Ejercicios

| # | Carpeta | Patrón |
|---|---------|--------|
| 01 | [`01_counter_with_channel/`](./01_counter_with_channel/) | Mismo contador, ahora con canal y un "owner" goroutine. |
| 02 | [`02_pipeline/`](./02_pipeline/) | Pipeline clásico: gen → square → sum. |
| 03 | [`03_fanout_fanin/`](./03_fanout_fanin/) | N workers procesando jobs, un colector. |
| 04 | [`04_signal_done/`](./04_signal_done/) | `chan struct{}` para señalizar terminación. |

## Comparación rápida — counter

```go
// Mutex
var mu sync.Mutex
var n int
mu.Lock(); n++; mu.Unlock()

// Atomic
var n int64
atomic.AddInt64(&n, 1)

// Channel (1 owner)
inc := make(chan int)
go func() { for d := range inc { n += d } }()
inc <- 1
```

Para un counter, **atomic > mutex > channel** en performance. Pero canales brillan cuando además de "incrementar" querés **ordenar, prioridad, filtrado, etc.**.

## Anti-patrones de canales

- **Canal sin cerrar** + `range` → deadlock.
- **Cerrar un canal desde el receptor** → panic.
- **Cerrar un canal con múltiples writers** sin sincronización → panic.
- **Buffer enorme "por si acaso"** → tapa bugs de backpressure.
