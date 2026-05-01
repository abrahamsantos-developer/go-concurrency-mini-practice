# Ejercicios — Módulo 03

## 1. Romper el `defer`

En `01_bookstore_fixed`, sacá el `defer` y poné `mu.Unlock()` al final del `if`. Después agregá un `return` temprano dentro del `if`. ¿Qué pasa la próxima vez que alguien intente comprar?

> Spoiler: deadlock. El mutex queda lockeado para siempre.

## 2. Doble Lock = self-deadlock

Modificá `02_safestore`: hacé que `Buy` llame a `Available` internamente (sin liberar el lock). Corré. ¿Qué pasa?

```go
func (s *SafeStore) Buy(id string) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    if s.Available(id) <= 0 { ... }   // ← Available también hace Lock
    ...
}
```

> `sync.Mutex` no es reentrante. El segundo `Lock` se cuelga eternamente.

## 3. Test con race detector

Convertí `02_safestore/main.go` en un test (`_test.go`) que arranque 100 goroutines comprando. Corré con `go test -race`. Verificá que no haya warnings.

## 4. RWMutex — escritor hambriento

En `03_rwmutex`, agregá un escritor que cada cierto tiempo llame `mu.Lock()`. Si los lectores son agresivos, ¿el escritor se starva? Investigá: ¿Go tiene "writer preference"?

## 5. Medí la diferencia BAD vs GOOD

Corré `04_short_sections` 5 veces. Anotá los tiempos. Calculá el factor. Debería rondar **10×**. Esa es la diferencia entre serializado y paralelo.
