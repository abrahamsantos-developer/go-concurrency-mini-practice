# Ejercicios — Módulo 05

## 1. Pipeline cancelable

Modificá `02_pipeline` para aceptar un `done <-chan struct{}` en cada stage. Si `done` se cierra, cada stage tiene que cortar y cerrar su canal de salida. Esto te enseña el patrón "explicit cancellation" antes de pasar a `context.Context`.

## 2. Fan-out con job lento

En `03_fanout_fanin`, hacé que el job 5 tarde 5 segundos. ¿Bloquea a los demás? ¿Por qué no? (Spoiler: cada worker es independiente.)

## 3. Romper el closer

En `03_fanout_fanin`, comentá `close(results)`. Corré. ¿Qué pasa? ¿Por qué?

## 4. Cerrar un canal con múltiples writers

Intentá: lanzá 3 goroutines que escriben al mismo canal y cierren el canal cada una al terminar. Vas a tener `panic: close of closed channel`. La regla:

> El **único** que cierra un canal es el **único** writer (o un coordinador externo).

## 5. Mutex vs channel — eligí

Para cada caso, decidí qué usar:

1. Cache global de configuración con muchas lecturas y pocas escrituras → ?
2. Pipeline ETL: leer CSV, transformar, insertar en DB → ?
3. Counter de requests por endpoint → ?
4. Worker pool que procesa imágenes desde una cola → ?
5. Singleton de conexión a Redis → ?

Respuestas al final de tu propio razonamiento, no acá.

## 6. Lectura: el "Go Memory Model"

Después de este módulo, leé https://go.dev/ref/mem — solo las primeras 2 secciones. Vas a entender por qué los canales y mutexes establecen "happens-before" relationships y por qué eso es lo que realmente te salva, no la "atomicidad".
