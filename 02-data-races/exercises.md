# Ejercicios — Módulo 02

## 1. Confirmá el race con tu propio output

Corré `01_bookstore_race` SIN `-race` 20 veces. ¿Cuántas veces se "vendió" 2 veces el libro?

```bash
for i in {1..20}; do go run ./02-data-races/01_bookstore_race; done
```

## 2. ¿Cuán mal es `02_counter_race`?

Subí el loop a 100,000. Corré 5 veces sin `-race`. Anotá los valores. La pérdida porcentual te va a sorprender.

## 3. Race "fantasma": map

Reemplazá la `Config` de `03_partial_read` por un `map[string]int`. Corré con `-race`. Ahora lo "interesante": en Go, escribir y leer un map concurrentemente **crashea el programa** (`fatal error: concurrent map ... iteration / writes`).

```go
m := map[string]int{"a": 1}
// goroutine A: m["a"] = 2
// goroutine B: _ = m["a"]
```

## 4. Race vs corrección

Pregunta de diseño: ¿podés tener un programa SIN races pero igual incorrecto?

> Sí. Race-free ≠ correcto. Solo significa "los accesos están sincronizados". Tu lógica de negocio puede igual estar mal (ej: orden incorrecto de operaciones).

## 5. Anticipá el módulo 03

Antes de mirar el módulo siguiente, intentá arreglar `01_bookstore_race` vos mismo. Pista: necesitás un `sync.Mutex`.
