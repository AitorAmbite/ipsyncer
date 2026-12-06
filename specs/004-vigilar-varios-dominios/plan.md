# Plan de implementación — Vigilar varios dominios

**Rama real**: `t3/multi-domain-monitoring` | **Fecha**: 2026-12-06 | **Especificación**: [spec.md](spec.md)

**Entrada**: `specs/004-vigilar-varios-dominios/spec.md`. El identificador de funcionalidad que devuelve setup-plan es `004-vigilar-varios-dominios`; no implica crear ni cambiar la rama Git.

## Resumen

Sustituir el destino único por una colección persistente de registros A. Conservar intervalo, integración y destino existente mediante una migración transaccional ejecutada una sola vez. Un único worker recorre secuencialmente los destinos, obtiene una IPv4 por ciclo y guarda un resultado por destino. El panel permite añadir, retirar y sincronizar cada registro y muestra un resumen que distingue éxitos, fallos y pendientes.

## Contexto técnico

- **Lenguaje**: Go 1.26.0, fijado en `go.mod`.
- **Dependencias existentes**: Gin 1.12.0, modernc.org/sqlite 1.44.3, HTML con plantillas Go, JavaScript sin framework, Tailwind CSS 4.3.3. Sin nuevas dependencias.
- **Persistencia**: SQLite mediante `database/sql`, una conexión por proceso y volumen Docker existente.
- **Pruebas**: `testing`, dobles HTTP y temporización ya presentes; `go test`, detector de carreras, `go vet` y cobertura mínima global del 80 %.
- **Plataforma**: servidor Linux y Docker; aplicación web con rutas HTML y datos JSON.
- **Rendimiento**: complejidad lineal por ciclo y ninguna escritura DNS cuando coincide la IP. Sin máximo funcional de destinos ni promesa de capacidad ilimitada. Orden estable por identificador local.
- **Restricciones**: un ciclo activo por proceso; una petición manual pendiente; límites temporales por destino, no un presupuesto fijo de 25 segundos para toda la colección; respetar Retry-After del cliente existente.
- **Alcance**: administrador único, una integración, varias zonas y registros A, un origen IPv4 e intervalo global. No procesos distribuidos ni varios workers sobre la misma base.

## Comprobación de la constitución

Puerta previa a investigación: cumple. La petición amplía la selección única, mantiene el stack y no exige cambios de arquitectura.

Puerta posterior al diseño: cumple con las siguientes decisiones verificables:

- **Intención y trazabilidad**: historias 1–3 y FR-001–014 cubiertos en datos, contratos y guía de validación; no se amplía a IPv6 ni a múltiples proveedores.
- **Calidad**: verificar migración, aislamiento, concurrencia, contadores y contratos JSON frente a páginas HTML; no basta con compilar.
- **Seguridad**: mantener sesión y origen en mutaciones, validación de zona y registro, cifrado del token y revalidación antes de cada escritura. No incluir secretos en errores.
- **Revisiones**: código y seguridad siguen siendo obligatorios antes de una PR autorizada. Este plan no representa esas revisiones.
- **Flujo**: terminar esta fase con artefactos de diseño; tareas e implementación son fases posteriores.
- **KISS/DRY**: extender store/syncer/web, reutilizar cliente Cloudflare, gate y worker; sin ORM, colas externas ni workers por registro. Centralizar validación de destino y cálculo de estado.

No hay excepciones constitucionales ni decisiones bloqueantes pendientes.

## Estructura del proyecto

Documentación de esta funcionalidad:

```text
specs/004-vigilar-varios-dominios/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/http.md
└── checklists/requirements.md
```

Áreas de código previstas (todavía sin modificar):

```text
internal/store/sqlite.go
internal/store/migrations/004_multi_targets.sql
internal/store/sync.go
internal/store/cloudflare.go
internal/syncer/{service,check,manual,worker}.go
internal/web/{router,sync_target,dashboard_data,dashboard}.go
web/templates/dashboard.html
web/static/dashboard.js
README.md
```

Se adaptarán las pruebas existentes de estas áreas durante la implementación. `tasks.md` se generará después, sin cambiar la estructura del repositorio.

## Fase 0 — Investigación

[research.md](research.md) recoge decisiones y alternativas a partir del código local. Los puntos críticos son la ejecución idempotente de la migración, las revisiones por registro, el alcance del bloqueo al escribir, los timeouts y la semántica del resumen. No hacen falta nuevas bibliotecas ni investigación de servicios externos para este diseño.

## Fase 1 — Diseño

### Persistencia y transición

Aplicar una nueva migración registrada en una tabla de versiones dentro de la transacción de arranque. Crear colección y resultados por destino, copiar selección y resultado heredados compatibles y conservar intervalo. Los scripts 001–003 pueden seguir siendo idempotentes, pero 004 no vuelve a importar datos después de completarse. Dejar las columnas/tablas heredadas sin consumidores para minimizar el cambio inicial; no mantener escritura dual ni permitir que un binario antiguo gestione una base migrada. Documentar copia de seguridad y restauración conjunta de versión y base si se necesita volver atrás.

Cada alta/baja modifica solo una fila y aumenta la revisión de colección. Una identidad local monotónica no reutilizada distingue retirar y volver a añadir el mismo registro. Las altas requieren la revisión de colección mostrada antes de validar remotamente; se vuelve a comprobar al guardar. Las bajas y solicitudes manuales usan la generación del destino. Los conflictos se rechazan y el panel recarga; no se reenvían automáticamente intenciones obsoletas.

### Programación y sincronización

El worker toma una instantánea de destinos al comenzar cada ciclo periódico. Obtiene una IPv4 una vez con timeout existente de cinco segundos, y procesa cada destino con su propio timeout de 25 segundos. No hay un timeout global que deje sistemáticamente sin comprobar a los últimos destinos. El cierre del proceso cancela el ciclo.

Antes de escribir, adquirir el gate compartido con bajas y cambios de integración, releer destino e integración y confirmar generación, nombre, vigencia de credencial y pertenencia de zona. Mantener el gate durante la escritura HTTP, igual que ahora; no mantener una transacción SQL durante la red. Una baja confirmada no permite una escritura posterior; puede esperar a que termine una escritura en curso. Liberar entre destinos para permitir cambios de configuración. No mantener el gate durante todo el ciclo.

Un error individual no corta la iteración. Con limitación del proveedor, los siguientes destinos reciben estado `rate_limited` sin enviar peticiones mientras rija Retry-After. Esto cuenta como fallo, no como comprobación DNS satisfactoria. Si falla la IP común, registrar el fallo del ciclo para los destinos vigentes, sin escrituras. Errores locales de persistencia se registran sin secretos y no se convierten en éxito.

Mantener la espera desde el fin del ciclo. Añadir a una colección ya activa no reinicia el ciclo ni incorpora el destino a la instantánea en curso. Pasar de cero destinos elegibles a alguno, arrancar o cambiar el intervalo activa una comprobación al quedar libre. Si todos están bloqueados, esperar cambios de configuración. Una nueva integración despierta el worker, sin reactivar silenciosamente destinos renombrados o eliminados.

La acción manual comprueba solo el destino solicitado, con una nueva detección de IP, usando el mismo bucle; al terminar reinicia la espera con el intervalo vigente. Una solicitud en cola durante un ciclo se ejecuta después. La cola conserva como máximo un destino; repetidos para la misma generación se agrupan y otro destino recibe conflicto de ocupación. Una solicitud obsoleta se descarta antes de actuar. El estado en memoria se pierde al reiniciar, los resultados persistidos no.

### Contratos y presentación

[contracts/http.md](contracts/http.md) define operaciones explícitas de alta/baja, respuesta de colección y resultados. Retirar el contrato ambiguo `target:null`: un panel antiguo nunca debe borrar toda la vigilancia. La API y sus consumidores del propio repositorio se actualizan juntos; no consta un contrato público para consumidores externos.

La colección vigilada tiene una sección propia independiente del filtro y paginación del catálogo DNS. Cada fila muestra zona, nombre, estado, fecha y acciones. El catálogo marca pertenencia usando zona y registro. Renderizar con nodos de texto, preservando el escape existente. Los errores y cambios en una fila no eliminan otras filas confirmadas.

## Validación prevista

La guía [quickstart.md](quickstart.md) define comandos y resultados esperados. Priorizar pruebas de migración que se reabre después de retirar el destino heredado, escrituras bloqueadas por bajas/cambio de token, error individual con destinos posteriores, límite temporal por registro, una detección de IP por ciclo y cola manual por identidad. Adaptar los contratos de las pruebas web y los contadores. Ejecutar Go, carrera, vet, cobertura y compilación CSS en implementación; no se han ejecutado ahora porque no cambia código ejecutable.

## Complejidad

Sin infracciones. La tabla de versiones y la identidad de generación resuelven problemas actuales concretos: reimportación accidental y solicitudes antiguas tras retirar/recrear un registro. No se introduce historial ilimitado de resultados ni infraestructura nueva.
