# Ejercicios — Módulo 04

## 1. Romper el WaitGroup

En `01_waitgroup`, mové `wg.Add(1)` ADENTRO de la goroutine. Corré con `-race`. ¿Qué reporta? ¿Por qué es ilegal?

## 2. Reemplazar `sync.Once` por un `if instance == nil`

Hacelo. Corré con `-race` y 50 goroutines llamando `GetDB`. ¿Qué reporta? ¿Cuántas veces puede llegar a correrse `connectDB`?

## 3. Confirmá el closure bug

Cambiá la directiva `go 1.26` en `go.mod` por `go 1.21`. Corré `03_closure_bug`. Vas a ver `versionBuggy` imprimiendo `[5 5 5 5 5]` o similar. Restaurá `go 1.26` después.

## 4. Arreglar el cross-deadlock

En `05_cross_deadlock`, hacé que **ambas** goroutines tomen los locks en el mismo orden (`mu1` antes que `mu2`). Confirmá que ya no se cuelga.

## 5. Counter — atomic vs mutex vs canal

Implementá tres versiones de un contador concurrente que llegue a 1,000,000 desde 100 goroutines:

- `sync/atomic`
- `sync.Mutex`
- canal con un solo "owner" goroutine

Medí los tiempos. Anotá los resultados.

## 6. ¿Qué hace `sync.Once` con un panic?

Investigá: si la función pasada a `once.Do` paniquea, ¿qué pasa con la próxima llamada? ¿Se reintenta? ¿Por qué?
