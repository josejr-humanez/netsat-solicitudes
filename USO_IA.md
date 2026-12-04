# Uso de inteligencia artificial

## Herramienta

- **Claude Code** (modelo Claude Opus 5.5), dentro de VS Code, para implementar, verificar y documentar las fases 1 a 8 y los ajustes de cierre.
- **Claude (chat en claude.ai):** para analizar el enunciado, discutir los riesgos de N1–N4, redactar el borrador de `DECISIONES.md`, `PLAN.md`
  y `CLAUDE.md`, hacer un prototipo visual y revisar el proyecto antes de entregar. Revisé cada propuesta, ajusté lo que no compartía
  y adopté las decisiones antes de implementar.

## Cómo la usé

**1. Reglas antes de escribir código.** Antes de pedir código dejé escritos tres documentos:
- `DECISIONES.md`: mis decisiones sobre N1–N4, las suposiciones y las dudas para el equipo;
- `PLAN.md`: el trabajo dividido en fases con su verificación;
- `CLAUDE.md`: las reglas que la IA debía seguir. Las principales:
  - no cambiar el stack ni agregar dependencias sin preguntarme;
  - las seis reglas de seguridad no negociables y los códigos de error;
  - trabajar **una fase a la vez** y solo cuando yo la pidiera;
  - antes de escribir, decir en pocas líneas qué iba a hacer;
  - después, **explicarme cada archivo como a un desarrollador junior**, porque debo sustentarlo en vivo.

**2. Un ciclo por fase:**
1. Yo pedía la fase.
2. La IA proponía en pocas líneas qué archivos crearía y por qué, y señalaba los riesgos o las decisiones que debía conocer.
3. Escribía el código, corría `gofmt` y `go vet`, y **verificaba contra el servidor real**: peticiones con curl, consultas a la base de datos y revisión del log.
4. Marcaba las tareas en `PLAN.md` y me explicaba cada archivo.
5. Yo revisaba, pedía aclaraciones y **autorizaba cada commit**. Pedí, por ejemplo, qué son las variables de entorno, qué es un logger y resúmenes "paso a paso" del flujo.

**3. Decisiones que tomé yo:**
- N1–N4 y las suposiciones de `DECISIONES.md`, escritas antes de la implementación.
- Aceptar Go 1.26, que exige la versión actual del driver de SQLite, en vez de fijar una versión antigua.
- Autorizar el commit de cada fase. En una ocasión la herramienta bloqueó un commit que yo no había pedido de forma explícita, y lo autoricé después de revisar.

**4. Lo que delegué en la IA:** escribir el código, las pruebas y los borradores de la documentación, y ejecutar las verificaciones.
Cada archivo me lo explicó línea por línea antes de continuar.

## Ejemplo concreto: la instrucción de la Fase 1

La instrucción que usé (resumida):

> Lee CLAUDE.md, DECISIONES.md y PLAN.md antes de hacer cualquier cosa. Ejecuta la FASE 1 completa (esqueleto del servidor):
> módulo Go en backend/, `internal/config` con PORT y DB_PATH, servidor `net/http` con ReadHeaderTimeout, ReadTimeout,
> WriteTimeout e IdleTimeout, apagado ordenado con `signal.NotifyContext` + `server.Shutdown`, `GET /health`.
> Antes de escribir, dime qué archivos vas a crear y por qué. Corre gofmt y go vet. Verifica: GET /health (200), POST /health (405).
> Explícame cada archivo como a un desarrollador junior. No avances a la Fase 2.

Qué pasó:
- La IA advirtió **antes de escribir** que los 404 y 405 automáticos de Go salen en texto plano y no con el formato JSON único. Quedó registrado y se corrigió en la Fase 3.
- En la verificación, el apagado con Ctrl+C no se podía probar en ese entorno de Windows: la señal no llegaba al proceso. En vez de dar la prueba por buena, lo informó, buscó otra forma de enviar la señal y mostró en el log la secuencia `iniciando → señal recibida → detenido`.

## Ejemplos de errores de la IA que la verificación detectó

**1. Un bug que compilaba (lector de `.env`).** Para quitar la marca invisible BOM que agregan algunos editores de Windows, la IA escribió la secuencia `"﻿"`, pero el archivo quedó con el carácter literal y `gofmt` lo rechazó.
Al corregirlo con `sed`, la secuencia `\u` se interpretó como una orden de `sed` y el código quedó con el texto `"FEFF"`.
**Compilaba y pasaba `go vet`**, pero habría borrado el texto "FEFF" del inicio de cualquier línea. Se detectó al revisar la línea resultante, no gracias al compilador.
La solución final fue `string(rune(0xFEFF))`, sin secuencias de escape. *Lección: compilar no basta; hay que leer el resultado.*

**2. ¿Las pruebas prueban algo?** Las 15 pruebas pasaron a la primera. Para comprobar que no pasaban por casualidad se hicieron **pruebas de mutación**: romper una regla a propósito y verificar que alguna prueba falle.
- Se quitó `AND estado = 'PENDIENTE'` del `UPDATE` de decisión → fallaron 2 pruebas.
- Se hizo que el detalle ignorara la empresa → falló la prueba de aislamiento.

Esto además mostró que, aun con el primer bug, **el historial no se duplicaba**: el índice único de la base de datos frenó el segundo registro y la transacción deshizo todo.
La documentación OpenAPI se verificó igual: se comparó contra 28 respuestas reales y se comprobó que detectaba diferencias introducidas a propósito.

**3. Un detalle de formato.** `gofmt` convirtió `''` en una comilla tipográfica dentro de un comentario de documentación y dañó la explicación de una consulta SQL. Se detectó revisando el diff y el comentario se movió dentro de la función.

## Qué verifiqué y cómo

- **En cada fase, evidencia ejecutable** y no solo el código:
  - respuestas reales del servidor;
  - contenido de la base de datos: hashes en vez de tokens, eventos del historial;
  - el log: sin tokens, sin `Authorization`, sin cuerpos.
- **Concurrencia:** 10 y 20 decisiones simultáneas sobre la misma solicitud. Siempre ganó exactamente una y no se duplicó el historial.
- **Pruebas automatizadas** (`go test ./...`), repetidas varias veces seguidas para descartar resultados por azar.
- **Frontend:** se recorrió completo en Chrome sin ventana (con `chromedp`, una herramienta externa al proyecto) y se revisaron capturas de pantalla:
  - ingreso con un token inválido y luego con uno válido;
  - creación con tildes y con datos inválidos;
  - el solicitante no ve los botones de decisión;
  - el aprobador rechaza con y sin justificación;
  - el filtro por estado;
  - Brisa no ve nada de Alba.

  Con ese recorrido se encontraron y corrigieron dos problemas:
  - un detalle visual: una ruta que se partía a la mitad;
  - **en tamaño celular**, la vista bajaba hasta el detalle *antes* de que cargaran sus datos. La página todavía no era lo bastante alta y el desplazamiento quedaba corto. Se corrigió esperando a que termine la carga.

  Después pedí mejorar los mensajes de error, el diseño para celular y la experiencia de uso. Los mensajes del backend pasaron a español claro (`El título debe tener...`, `1.000.000.000`) sin cambiar el formato JSON, y el frontend los presenta con un título según el tipo de error.

  **Al probar la interfaz yo mismo, no me convenció.** La confirmación usaba el cuadro nativo del navegador (`window.confirm`, que muestra "localhost dice..." y no se puede diseñar) y el aspecto general era muy básico. Pedí rediseñarla:
  - diálogos propios con el resumen de la solicitud;
  - errores debajo de cada campo;
  - pestañas para filtrar;
  - el historial como línea de tiempo;
  - en celular, el detalle a pantalla completa con un botón "Volver", que reemplazó el desplazamiento automático.

  El rediseño se verificó de nuevo con el recorrido en Chrome, en escritorio y en celular.

  **En una segunda revisión rechacé el estilo** de la pantalla de ingreso (una portada con íconos y adornos) por verse genérico. Elegí un ingreso minimal, solo con tipografía, y dejar únicamente los íconos funcionales: cerrar y paginación.
  Al elegir dependencias, se fijó TypeScript 6.0 en vez de 7.0 porque la versión 7 cambia la API que usa `vue-tsc`.

## Límites y cuidados

- No compartí secretos reales con la herramienta: los tokens son de demostración y `.env` no se sube a Git.
- Las reglas de seguridad salieron del análisis que hice con Claude (chat) y quedaron escritas en `DECISIONES.md` y `CLAUDE.md` antes de programar.
  Claude Code las implementó y verificó; yo revisé y adopté el resultado.
- Lo que **no** se verificó: `go test -race`, que en Windows requiere CGO. Está registrado como pendiente.
- Revisé y entiendo cada archivo; puedo explicar cualquier línea en la sustentación.
