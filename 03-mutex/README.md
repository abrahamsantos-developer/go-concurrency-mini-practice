# 03 · sync.Mutex

> Cheatsheet: sección **"sync.Mutex"** del HTML.

## La analogía de Arundel

> "Una pizarra en el medio del local. Antes de tocar datos compartidos, escribís tu nombre (`Lock`). Cuando terminás, lo borrás (`Unlock`). El que llega y ve un nombre escrito, espera."

`Mut`ual `Ex`clusion: **una sola** goroutine a la vez puede ejecutar la sección crítica.

## El patrón — memorizalo

```go
mu.Lock()
defer mu.Unlock()
// acceso a datos compartidos acá
```

**¿Por qué `defer`?** Porque garantiza que el `Unlock` se ejecute aunque:

- la función haga `panic`,
- haya un return temprano por un error,
- te olvides al refactorizar.

Una `Lock` sin `Unlock` = **deadlock para siempre**.

## Dónde poner el mutex

Embebelo en el struct que protege. Convención fortísima:

```go
type SafeStore struct {
    mu     sync.Mutex      // vive AL LADO de lo que protege
    copies map[string]int
}
```

Si en una review ves un `sync.Mutex` global y datos en otro lado: olor.

## Cómo funciona la contención

1. A llama `mu.Lock()` — entra.
2. B llama `mu.Lock()` — **se bloquea** (va a la blocked queue).
3. A llama `mu.Unlock()` — B se desbloquea, va a ready.
4. El scheduler en algún momento corre B.

**Mantené las secciones críticas cortas.** Nunca hagas I/O (HTTP, disco, DB) sosteniendo un mutex.

## RWMutex

```go
mu.RLock()   // muchos lectores en simultáneo
mu.RUnlock()

mu.Lock()    // bloquea TODOS, lectores y escritores
mu.Unlock()
```

Usalo cuando lecturas >> escrituras (cache, config, catálogo).

## Ejercicios

| # | Carpeta | Qué muestra |
|---|---------|-------------|
| 01 | [`01_bookstore_fixed/`](./01_bookstore_fixed/) | El bookstore del módulo 02 ya sin race. |
| 02 | [`02_safestore/`](./02_safestore/) | Patrón "mutex embebido en el struct". |
| 03 | [`03_rwmutex/`](./03_rwmutex/) | Comparación Mutex vs RWMutex (con benchmark). |
| 04 | [`04_short_sections/`](./04_short_sections/) | Por qué hacer I/O bajo lock es un crimen. |
