# Go Concurrency — Mini Práctica

Tutorial local basado en los ensayos de **John Arundel (The Deeper Love of Go)** y el cheatsheet `go-concurrency-interview-prep.html`.

> Filosofía: **Romper > Entender > Arreglar > Repetir.**
> Cada módulo trae código que **falla a propósito**, código que lo **arregla**, y ejercicios para que vos lo rompas de nuevo.

---

## Cómo usar este repo

Cada carpeta es un módulo autocontenido. Adentro vas a encontrar:

- `README.md` — la teoría conectada al HTML, en castellano-llano.
- Archivos `NN_nombre.go` numerados — ejecutalos en orden.
- `exercises.md` — retos para romperlo vos mismo.

### Comandos clave

```bash
# Correr un archivo específico
go run 01-goroutines-scheduler/01_starvation.go

# Detector de races (TU MEJOR AMIGO)
go run -race 02-data-races/01_bookstore_race.go

# Tests con race detector
go test -race ./...
```

---

## Mapa del recorrido

| # | Módulo | Pregunta que responde |
|---|--------|------------------------|
| 01 | [Goroutines & Scheduler](./01-goroutines-scheduler/) | ¿Por qué `go f()` no significa "corré ahora"? |
| 02 | [Data Races](./02-data-races/) | ¿Por qué dos goroutines pueden "comprar" el último libro? |
| 03 | [sync.Mutex](./03-mutex/) | ¿Cómo protejo el estado compartido sin matar performance? |
| 04 | [Patrones senior](./04-patterns/) | WaitGroup, Once, closure bug, deadlocks. |
| 05 | [Mutex vs Channel](./05-mutex-vs-channel/) | ¿Cuándo usar qué? La regla de Rob Pike. |

---

## Modelo mental (del HTML, sin perderlo de vista)

```diagram
╭─────────────╮      ╭─────────────╮      ╭──────────────╮
│ Concurrency │      │ Parallelism │      │     Go       │
│  estructura │      │  ejecución  │      │  te da AMBOS │
│ tasks "in   │      │ tasks SIMUL │      │  goroutines  │
│  progress"  │      │   en N CPUs │      │ + scheduler  │
╰─────────────╯      ╰─────────────╯      ╰──────────────╯
```

**Estados de una goroutine:**

```diagram
NEW ──▶ READY ⇄ RUNNING ⇄ BLOCKED ──▶ DONE
```

El scheduler **solo mira la ready queue** cuando la goroutine actual **se bloquea o termina**. Esa frase es la llave de todo.

---

## La técnica de Arundel: "Be the scheduler"

Para cada línea de código concurrente, preguntate:

1. ¿Qué goroutines existen ahora?
2. ¿En qué estado está cada una? (`ready`, `running`, `blocked`)
3. ¿Qué evento causa la próxima transición?

Hacé esto a mano, en papel. Es sistemático, no intuitivo.

---

Empezá por [`01-goroutines-scheduler/`](./01-goroutines-scheduler/).
