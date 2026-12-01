# Entrevista técnica: Golang Senior/Expert (+5 años)

> Documento del entrevistador: contiene las respuestas. Al candidato solo se le enseña `candidato/main.go` **de la rama `main`**.

| Bloque | Duración | Contenido |
|---|---|---|
| 1. Conceptos | 15 min | 7 preguntas, unos 2 min cada una |
| 2. Lectura de código | 10-13 min | Explica `LoadPrices` (4-5 min) y responde a 3 preguntas |
| 3. Completar un método | 5-7 min | Implementa `PriceCache.Get` (3-4 líneas) |

Los bloques 2 y 3 suman 15-20 min. La entrevista completa dura 30-35 min, sin contar presentación ni cierre.

**Inglés (B2):** haz al menos dos preguntas en inglés y una repregunta sin preparar. Las preguntas 1 y 5 ya incluyen la
versión en inglés. Evalúa el idioma aparte del contenido técnico.

---

## Bloque 1. Conceptos (15 min)

- **Esperado:** lo que debería saber un senior.
- **Destaca:** detalles que apuntan a un nivel expert.

Si responde bien, pasa a la siguiente. Si falla una pregunta o no la conoce, cámbiala por otra de la reserva.

### Go

**1. ¿Qué es una goroutine y en qué se diferencia de un hilo del sistema operativo?**
*🇬🇧 What is a goroutine, and how is it different from an OS thread?*

- **Esperado:** es una función que se ejecuta de forma concurrente y que gestiona el runtime de Go, no directamente el
  sistema operativo. Es mucho más ligera que un hilo: su stack empieza siendo pequeño y puede crecer. Muchas goroutines
  se reparten entre pocos hilos.
- **Destaca:** explica el scheduler (G-M-P), `GOMAXPROCS` o los goroutine leaks, y distingue concurrencia (organizar
  varias tareas que avanzan a la vez) de paralelismo (ejecutarlas en el mismo instante).

**2. ¿Qué diferencia hay entre un canal con buffer y uno sin buffer?**

- **Esperado:** sin buffer, quien envía espera a que otro reciba, y al revés. Con buffer, enviar solo bloquea si está
  lleno y recibir, si está vacío.
- **Destaca:** el buffer no sustituye a un buen diseño de la sincronización. Sabe usar `select` y cuándo es más
  sencillo un mutex.

**3. ¿Para qué sirve `context.Context`?**

- **Esperado:** para propagar cancelaciones, timeouts y datos de una petición. Suele ser el primer parámetro, y hay que
  llamar a `cancel` para liberar recursos, normalmente con `defer cancel()`.
- **Destaca:** cancelarlo **no detiene una goroutine por sí solo**: el código debe comprobarlo (`ctx.Done()`) o pasarlo
  a operaciones que lo respeten. `WithValue` no es para parámetros opcionales.

**4. ¿Cómo funcionan las interfaces en Go?**

- **Esperado:** un tipo las implementa de forma implícita si tiene todos sus métodos; no existe `implements`. Conviene
  que sean pequeñas. Ayudan a desacoplar el código y a probarlo.
- **Destaca:** suelen definirse donde se usan. Una interfaz que contiene un puntero `nil` **no es igual a `nil`**,
  porque conserva el tipo.

**5. ¿Cómo se gestionan los errores en Go? ¿Cuándo usarías `panic`?**
*🇬🇧 How do you handle errors in Go? When would you use panic?*

- **Esperado:** los errores se devuelven como valores y se comprueban. Se añade contexto con
  `fmt.Errorf("...: %w", err)`, y se comprueban con `errors.Is` (un error concreto) o `errors.As` (un tipo de error).
  `panic` se reserva para errores de programación o situaciones en las que no se puede continuar.
- **Destaca:** con `%v`, `errors.Is` ya no encuentra el error original. Evita registrar el mismo error en cada capa.
  Sabe que `recover` solo funciona en una función diferida de la misma goroutine.

### Programación general

**6. ¿Qué significa que una operación HTTP sea idempotente? ¿Lo son `GET`, `PUT`, `DELETE` y `POST`?**

- **Esperado:** repetir la misma petición tiene el mismo efecto previsto en el servidor que hacerla una vez. `GET`,
  `PUT` y `DELETE` son idempotentes; `POST` no lo es por definición. Es importante para reintentar con seguridad.
- **Destaca:** la respuesta puede cambiar (un segundo `DELETE` puede devolver 404). Se puede evitar que un `POST` se
  procese dos veces con una clave de idempotencia. Lo relaciona con los mensajes duplicados en Kafka.

**7. ¿Qué es una transacción de base de datos? ¿Cuándo la usarías?**

- **Esperado:** agrupa varias operaciones para que se apliquen todas o ninguna. Ejemplo: una transferencia entre
  cuentas. Conoce ACID: atomicidad, consistencia, aislamiento y durabilidad.
- **Destaca:** habla de niveles de aislamiento, bloqueos y transacciones cortas. Entre microservicios, una transacción
  local no basta: menciona sagas u outbox.

### Reserva

Úsalas para sustituir una pregunta o profundizar. Las que llevan **(v)** tratan conocimientos valorables en la oferta:
no saberlas no penaliza.

| Pregunta | Respuesta breve |
|---|---|
| ¿En qué se diferencian un array y un slice? | El tamaño del array es fijo y forma parte de su tipo; al asignarlo se copia entero. Un slice tiene un puntero a un array, longitud y capacidad. Dos slices pueden compartir datos, y `append` puede modificar el array compartido o crear otro |
| ¿Cuándo usarías un receptor por puntero? | Si el método modifica el valor, si el tipo es grande o si contiene algo que no se debe copiar, como un mutex |
| ¿Cómo funciona `defer`? | Aplaza una llamada hasta que termina la función. Las llamadas se ejecutan en orden inverso, y los argumentos se evalúan al llegar al `defer`. Dentro de un bucle puede acumular recursos abiertos |
| ¿Cómo se reutiliza código en Go sin herencia? | Con composición, incluido el *embedding*, que promociona campos y métodos. No es herencia: el tipo exterior no es un subtipo del interior. Las interfaces aportan polimorfismo |
| ¿Qué es la inyección de dependencias? | Pasar las dependencias desde fuera en lugar de crearlas dentro. Reduce el acoplamiento y facilita los tests. En Go suele bastar con un constructor, sin framework |
| ¿Qué coste tiene buscar en un slice sin ordenar y en un map? | O(n) en el slice y O(1) de media en el map. Con pocos elementos, el slice puede ser más rápido |
| ¿Qué diferencia hay entre un test unitario y uno de integración? | El unitario prueba una parte aislada y suele ser rápido. El de integración comprueba que varias partes funcionan juntas, por ejemplo, con una base de datos real. En Go son habituales los tests en tabla con `t.Run` |
| ¿Para qué sirve un índice? ¿Qué coste tiene? | Acelera ciertas búsquedas y ordenaciones, pero ocupa espacio y ralentiza las escrituras. `EXPLAIN` ayuda a ver si se usa |
| ¿Cuándo elegirías SQL y cuándo NoSQL? | SQL, si hay relaciones, transacciones y consultas variadas. NoSQL, si su modelo encaja con los datos, los accesos y la escala. NoSQL no siempre es más rápido, y algunas bases admiten transacciones |
| Si un servicio del que dependes falla, ¿cómo evitas que el fallo se extienda? | Con timeouts, pocos reintentos con espera creciente y aleatoria (backoff y jitter) si la operación es segura de repetir, circuit breaker y límites de concurrencia |
| **(v)** ¿Cuándo usarías gRPC en lugar de REST? | Suele encajar entre servicios internos: contrato con Protobuf, generación de código y streaming. REST/JSON suele ser más sencillo para APIs públicas y navegadores |
| **(v)** ¿Cómo garantiza Kafka el orden? | Solo dentro de cada partición. Con la misma clave, los mensajes suelen ir a la misma partición, aunque aumentar las particiones puede cambiarlo. Si se confirma el offset tras procesar, puede haber duplicados |
| **(v)** ¿Qué diferencia hay entre una imagen y un contenedor? | La imagen es la plantilla inmutable; el contenedor es una instancia de ella. En Go, un build multi-stage permite crear imágenes pequeñas |
| **(v)** ¿Qué diferencia hay entre liveness y readiness en Kubernetes? | Si liveness falla repetidamente, se reinicia el contenedor. Si falla readiness, el pod deja de recibir tráfico de los Services |
| **(v)** ¿Cómo accedería una aplicación a un servicio de AWS o Azure sin guardar claves? | Con una identidad gestionada por la plataforma: roles de IAM en AWS o Managed Identity en Azure, con los permisos mínimos |
| **(v)** ¿Qué pasos tendría tu pipeline de CI/CD? | Lint, tests (también con `-race`), análisis de seguridad, build y despliegue gradual, con una forma rápida de volver atrás |

> **Antes del bloque 3, no preguntes** por el acceso concurrente a maps, por `Mutex`/`RWMutex` ni por cómo saber si una
> clave existe en un map: darías pistas para el ejercicio. Tampoco preguntes antes del bloque 2 qué pasa al cerrar un
> canal o al leer de uno cerrado. Si el candidato saca el tema, no pasa nada.

---

## Bloque 2. Lectura de código (10-13 min)

Enseña `candidato/main.go` **de la rama `main`** (en `solucion` ya está resuelto) y dale 1-2 minutos para leerlo **sin ejecutarlo**. Dile que `Get` está
incompleto y que lo verá después. Puedes empezar así:

> «Este programa carga precios de productos en una caché. Céntrate en `LoadPrices` y explícame, paso a paso, qué hace.»

**Explicación esperada**

1. Crea el canal `jobs`, para repartir los productos, y `errs`, para guardar los errores.
2. Lanza `workers` goroutines (**worker pool**), que limitan las llamadas simultáneas a `fetch`.
3. Cada worker lee productos de `jobs`, obtiene su precio y lo guarda en la caché. **Si hay un error, lo envía a `errs`
   y termina.**
4. La función principal envía los productos, cierra `jobs`, espera a los workers con `wg.Wait()`, cierra `errs` y
   devuelve el primer error guardado o `nil`.

Las preguntas van de menor a mayor dificultad. **Si hay poco tiempo, haz la 1 y la 3.**

### Pregunta 1. ¿Para qué sirve `close(jobs)`? ¿Qué pasaría si lo quitamos?

**Respuesta:** indica que no habrá más productos. El `for range` de cada worker termina cuando el canal está cerrado y
ya no quedan valores. Sin `close(jobs)`, los workers se quedan esperando, nunca llaman a `wg.Done()` y `wg.Wait()` se
bloquea. En este programa se produce `fatal error: all goroutines are asleep - deadlock!`.

**Pista:** «¿Cuándo termina el `for sku := range jobs`?»

### Pregunta 2. ¿Por qué `errs` tiene buffer? ¿Qué devuelve `<-errs` si no ha habido errores?

**Respuesta:** los errores no se leen hasta después de `wg.Wait()`. Sin buffer, un worker con un error se bloquearía al
enviarlo, no llegaría a `wg.Done()` y `wg.Wait()` también se bloquearía: **deadlock**. Como cada producto genera un
error como máximo, `len(skus)` siempre es suficiente.

Si no hay errores, devuelve `nil`: leer de un canal **cerrado y vacío** devuelve el valor cero del tipo, que para
`error` es `nil`. Sin `close(errs)`, esa lectura se bloquearía.

**Pista:** «¿Quién lee de `errs`, y en qué momento?»

**Destaca:** con el código actual bastaría un buffer de tamaño `workers`, porque cada worker termina con su primer error.

### Pregunta 3 (la más importante). Con 2 workers y 3 productos, ¿qué pasa si fallan los dos primeros?

**Respuesta:** hay un **deadlock**. Cada worker recibe un producto, falla y termina con `return`. Nadie queda leyendo de
`jobs`, así que `jobs <- sku` se bloquea al enviar el tercero. `LoadPrices` no llega a `close(jobs)` ni devuelve el
error. Ocurre siempre que **terminan todos los workers y aún quedan productos por enviar**.

En este programa, Go detecta el bloqueo y se detiene con `all goroutines are asleep`. En un servicio con otras
goroutines activas, **normalmente no avisaría**: esa llamada se quedaría bloqueada.

**Pista:** «Después de esos dos errores, ¿cuántos workers quedan leyendo de `jobs`?»

**Repregunta: ¿cómo lo arreglarías?** Basta con que lo explique:

- **Lo más sencillo (aplicado y comentado en la rama `solucion`):** cambiar `return` por `continue`. Los workers siguen con los demás productos, y la función
  devuelve el primer error guardado. El buffer de `len(skus)` pasa a ser necesario: con uno menor, podría haber otro
  bloqueo.
- **Para parar al primer error:** crear un contexto cancelable, pasarlo a `fetch`, cancelarlo cuando haya un error y
  usar `select` con `ctx.Done()` al enviar a `jobs`. Como se puede salir del bucle de envío antes de tiempo, también
  hay que asegurarse de cerrar `jobs`, esperar a los workers y devolver el error original.
- **También es válido** usar `errgroup` con un límite, explicando cómo deja de lanzar trabajo cuando hay un error.

**Otros detalles que suman si los menciona:**

- Con `workers <= 0` y algún producto que cargar, también hay un deadlock; convendría validarlo.
- `LoadPrices` pasa `ctx` a `fetch`, pero no lo comprueba al enviar a `jobs`.
- Solo se devuelve un error y los demás se pierden; `errors.Join` permite devolverlos todos.
- Si hay un error, la caché puede quedar cargada solo en parte.

---

## Bloque 3. Completar un método (5-7 min)

Pídele que complete `PriceCache.Get`:

> «Completa `Get`. Debe devolver el precio y si el producto está en la caché. Varias goroutines pueden usarla a la vez.»

Puede escribir en su editor mientras comparte pantalla. Como es un único fichero, se ejecuta sin más configuración con
`go run main.go`. También puede dictarte el código.

**Solución de referencia (4 líneas)**

```go
func (c *PriceCache) Get(sku string) (int, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	price, ok := c.prices[sku]
	return price, ok
}
```

**Resultado de `go run main.go`**

| Antes | Después |
|---|---|
| `0 false`<br>`0 false` | `1999 true`<br>`0 false` |

> **El resultado no demuestra que el método sea correcto:** sin el lock se imprime lo mismo, porque `main` llama a `Get`
> cuando los workers ya han terminado. Revisa siempre el lock.

| Qué hace | Cómo valorarlo |
|---|---|
| Usa `RLock` y `defer RUnlock`, y devuelve `price, ok` | Correcto |
| Usa `Lock` y `Unlock` | Es seguro, pero impide las lecturas simultáneas. Pregúntale por `RLock` |
| Usa `RLock` y `RUnlock` sin `defer` | Correcto si lo libera siempre, después de leer el map y antes de salir |
| Escribe `return c.prices[sku]` | **No compila:** en un `return` hay que obtener antes los dos valores con `price, ok :=` |
| Devuelve `price, price != 0` | Incorrecto: un producto de precio 0 parecería no estar en la caché |
| No usa ningún lock | Fallo importante: hay una data race si se escribe a la vez. Pregúntale: «¿Y si otra goroutine llama a `Set`?» |
| Combina `RLock` con `Unlock` | Fallo importante: provoca un error fatal, porque el bloqueo de lectura se libera con `RUnlock` |

**Preguntas opcionales si termina pronto**

- **¿Por qué `RWMutex` y no `Mutex`?** Permite varias lecturas a la vez, pero tiene más coste. Compensa con muchas
  lecturas y pocas escrituras, sobre todo si las lecturas no son muy breves. Lo mejor es medirlo.
- **¿Qué puede pasar si lees y escribes en un map a la vez sin lock?** Es una data race. El runtime puede detectarla y
  terminar el programa con `fatal error: concurrent map read and map write`, que no se captura con `recover`. No
  siempre lo detecta; `go test -race` ayuda a encontrar estos casos si se producen durante los tests.
- **¿Por qué el receptor es un puntero?** Para no copiar el mutex. Cada copia tendría su propio lock, pero compartiría
  el mismo map, que quedaría sin protección. `go vet` suele detectarlo.

---

## Evaluación

Puntúa cada apartado de 1 a 5: **1** = insuficiente, **3** = nivel senior y **5** = nivel expert. El 2 y el 4 son
intermedios. Los criterios son orientativos; ajústalos con tu equipo.

| Apartado | 1 | 3 | 5 |
|---|---|---|---|
| **Conceptos de Go** (1-5) | Falla conceptos básicos | Responde bien a casi todo lo esperado | Añade matices y ejemplos reales en casi todas |
| **Programación general** (6-7) | Conocimientos superficiales | Responde bien a lo esperado | Compara alternativas a partir de su experiencia |
| **Lectura de código** | No sigue el flujo ni con pistas | Lo explica bien y resuelve la pregunta 3, quizá con una pista | Ve el deadlock sin ayuda y compara soluciones |
| **Completar el método** | No lo consigue o no entiende para qué sirve el lock, ni con ayuda | Lo resuelve bien, quizá con una pista pequeña | Lo resuelve sin ayuda y explica sus decisiones |

Si cambias alguna de las 7 preguntas por otra de la reserva, puntúala en el apartado que corresponda a su tema.

| Recomendación | Criterio orientativo |
|---|---|
| **Expert** | 4 o más en todos los apartados, y un 5 en Conceptos de Go o en Lectura de código |
| **Senior** | 3 o más en todos, sin llegar a expert |
| **Dudoso** | Un solo apartado con un 2 y los demás con 3 o más |
| **No encaja** | Algún 1, o dos o más apartados con un 2 |

Para recomendarlo como senior o expert, también debe cumplir los **requisitos**: **+5 años con Go**, confirmados con
proyectos concretos, e **inglés B2 o superior**. Esta entrevista solo orienta sobre el inglés oral. Los conocimientos
valorables pueden servir para desempatar, y la ubicación no se evalúa.

**Para valorar B2:** entiende las preguntas y la repregunta, explica una idea técnica con cierto detalle y puede aclarar
un malentendido. No penalices el acento ni los errores que no dificulten entenderle.

### Plantilla de notas

```text
Candidato/a:                         Fecha:              Entrevistador/a:

+5 años con Go:  sí / no             Inglés B2+:  sí / no / dudoso

                         Nota (1-5)    Notas
Conceptos de Go
Programación general
Lectura de código                      Deadlock: sin ayuda / con pista / no lo ve
Completar el método                    Lock: sin ayuda / con pista / no lo usa

Valorables (Docker, Kubernetes, AWS/Azure, CI/CD, Kafka, gRPC):
Puntos fuertes:
Dudas:

Recomendación:  expert / senior / dudoso / no encaja
Motivo:
```
