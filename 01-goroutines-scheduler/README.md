# 01 · Goroutines & Scheduler

> Cheatsheet: sección **"Goroutines & the Scheduler"** del HTML.

## La idea en una frase

`go f()` **no** significa "corré esto ahora". Significa: **"agregalo a la ready queue, se va a correr… tal vez."**

## ¿Por qué importa?

Porque si vos asumís que las goroutines arrancan inmediatamente, vas a escribir bugs que:

- No fallan en tu máquina.
- No fallan en CI (a veces).
- Fallan en producción a las 3am.

## Ejercicios en orden

| # | Carpeta | Qué pasa |
|---|---------|----------|
| 01 | [`01_starvation/`](./01_starvation/) | Goroutine **B nunca corre**. ¿Por qué? |
| 02 | [`02_starvation_fixed/`](./02_starvation_fixed/) | Lo arreglamos cediendo el CPU. |
| 03 | [`03_yield_sleep/`](./03_yield_sleep/) | `time.Sleep` no spin-loopea: bloquea. |
| 04 | [`04_be_the_scheduler/`](./04_be_the_scheduler/) | Practicá la técnica de Arundel a mano. |

## Estados de una goroutine

```diagram
        ╭──────╮
        │ NEW  │  ← go f() la creó
        ╰───┬──╯
            │
            ▼
        ╭───────╮  CPU libre   ╭─────────╮
        │ READY │ ───────────▶ │ RUNNING │
        ╰───┬───╯              ╰────┬────╯
            ▲                       │ blocks
            │ unblock               ▼
            │                  ╭─────────╮
            ╰───── timer/io ── │ BLOCKED │
                               ╰─────────╯
                                    │ termina
                                    ▼
                                ╭──────╮
                                │ DONE │
                                ╰──────╯
```

**Regla de oro:** el scheduler **solo cambia de goroutine** cuando la actual se **bloquea, cede, o termina**. Mientras una goroutine corra en un loop tight sin bloquear, las demás esperan.

## Cómo correr cada ejemplo

```bash
go run ./01-goroutines-scheduler/01_starvation
```

> Tip: corré el mismo ejemplo varias veces. La concurrencia es **no-determinista**: el output puede cambiar.
