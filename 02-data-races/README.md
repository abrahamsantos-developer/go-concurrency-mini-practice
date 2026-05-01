# 02 · Data Races

> Cheatsheet: sección **"Data Races"** del HTML.

## Definición exacta

> Un **data race** ocurre cuando dos goroutines acceden a la misma variable concurrentemente Y al menos uno de los accesos es **WRITE**.

## El test de las 2 preguntas

1. ¿Acceden múltiples goroutines a la misma variable?
2. ¿Al menos uno escribe?

Si las dos respuestas son **sí** → tenés data race.

## ¿Por qué importa?

Una data race en Go no solo te da resultados raros. Es **undefined behavior**:

- El compilador puede reordenar reads/writes.
- Una lectura puede ver un valor "a medio escribir" (ej: media palabra de 64 bits en CPUs de 32).
- Tu programa puede crashear, colgarse, o dar resultados perfectos en dev y desastrosos en prod.

## El detector de races (TU MEJOR AMIGO)

```bash
go run -race ./02-data-races/01_bookstore_race
go test -race ./...
```

Penalty: ~5–10× más lento. Memoria: ~5–10× más. **Siempre en CI. Nunca en binarios de producción.**

## Ejercicios

| # | Carpeta | Bug que ilustra |
|---|---------|------------------|
| 01 | [`01_bookstore_race/`](./01_bookstore_race/) | TOCTOU clásico — los dos compran el último libro. |
| 02 | [`02_counter_race/`](./02_counter_race/) | `i++` no es atómico. |
| 03 | [`03_partial_read/`](./03_partial_read/) | Lecturas también necesitan protección. |

## La regla que la gente olvida

> Las **lecturas también** necesitan protección. Si B está escribiendo mientras A lee, A puede ver basura. Toda goroutine que toca datos compartidos mutables tiene que ser "lock-aware".

## Cómo leer el output del race detector

```text
WARNING: DATA RACE
Read at 0x00c000018088 by goroutine 6:
  main.main.func1()
      .../main.go:11   ← acá lee
Previous write at 0x00c000018088 by goroutine 7:
  main.main.func2()
      .../main.go:18   ← acá escribió
```

- Misma dirección de memoria (`0x...`).
- Una operación es read, otra write.
- Te muestra la goroutine, archivo y línea.
