# Tareas — Vigilar varios dominios

**Entrada**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md), [data-model.md](data-model.md), [contratos HTTP](contracts/http.md) y [quickstart.md](quickstart.md).

**Estado**: Implementación y validación automatizada realizadas; T036 conserva pendiente la prueba interactiva con navegador/proveedor real. Véase validation.md.

**Organización**: tareas por historia; rutas relativas a la raíz del repositorio. `[P]` identifica trabajo en archivos distintos que puede hacerse en paralelo al llegar a su bloque, respetando las dependencias indicadas. Las verificaciones de regresión materializan los escenarios de aceptación y la estrategia de validación del plan. No se añade infraestructura ni dependencias.

## Fase 1 — Preparación

**Objetivo**: fijar los contratos de trabajo y preparar datos de prueba reutilizables.

- [x] T001 Contrastar `specs/004-vigilar-varios-dominios/contracts/http.md` y `specs/004-vigilar-varios-dominios/data-model.md` con `internal/store/sync.go`, `internal/store/cloudflare.go`, `internal/syncer/worker.go` y `internal/web/dashboard_data.go`; registrar en `specs/004-vigilar-varios-dominios/validation.md` el estado inicial y cualquier discrepancia bloqueante antes de implementar, sin inventar comprobaciones superadas.
- [x] T002 Preparar fixtures de base heredada con scripts 001–003, destino nulo/activo/bloqueado, resultado compatible/incompatible e intervalo no predeterminado en `internal/store/multi_targets_test.go`; reutilizar los helpers existentes sin crear un segundo esquema de producción.

## Fase 2 — Fundamentos compartidos

**Objetivo**: disponer de persistencia y modelos comunes antes de trabajar en las historias.

- [x] T003 Crear `internal/store/migrations/004_multi_targets.sql` con colección, resultados, metadatos de revisión y ciclo, y registro de migración según `data-model.md`: ID «entero generado monotónico, no reutilizable», pareja zona-registro con «restricción UNIQUE conjunta», nombre «obligatorio» e invalid_reason «vacío, zone_out_of_scope o record_unavailable»; restringir estados de resultado a «unchanged, updated, error», tipo de ciclo a «periodic/manual» y estado a «running/completed/interrupted». No duplicar la configuración global de intervalo.
- [x] T004 Integrar 004 en la transacción de `internal/store/sqlite.go` con marcador de aplicación única; copiar el destino, bloqueo y solo el resultado heredado compatible, conservando intervalo/revisiones y sin reimportar datos en posteriores aperturas; dejar estructuras singulares sin consumidores nuevos y hacer rollback completo ante fallo.
- [x] T005 Añadir modelos y lectura coherente de colección, metadatos, ciclo y resultados en `internal/store/sync.go`: timestamps «UTC RFC3339Nano», public_ip «IPv4 observada o vacío si falla detección», reason «código controlado; nunca respuestas crudas ni credenciales», target_id «generación de selección, única» y clasificación periódica independiente del resultado manual. Conservar validación de intervalo existente.
- [x] T006 Verificar T003–T005 en `internal/store/multi_targets_test.go`: base nueva y heredada, conservación de destino/intervalo/resultado compatible, resultado incompatible descartado, reapertura repetida, unicidad y rollback; demostrar que retirar después de migrar y reabrir no restaura el destino antiguo.

**Punto de control**: esquema y lectura disponibles; ninguna historia comienza antes de T006.

## Fase 3 — US1: Mantener varios dominios vigilados (P1)

**Objetivo**: seleccionar y retirar destinos independientemente, sin perder configuración.

**Prueba independiente**: tres registros de dos zonas sobreviven recarga/reinicio; añadir uno repetido no duplica; retirar uno conserva exactamente los otros dos. Incluye la migración del destino único.

### Pruebas de aceptación y regresión

- [x] T007 [P] [US1] Añadir casos de altas/bajas y generaciones en `internal/store/multi_targets_test.go`: operación sobre una fila, revisión de colección atómica, duplicado idempotente, baja con resultado eliminado, generación nueva al recrear/reactivar y rechazo de intenciones obsoletas; sin pérdida de operaciones confirmadas sobre otros destinos.
- [x] T008 [P] [US1] Añadir casos HTTP de alta/baja/reactivación en `internal/web/sync_target_test.go`: sesión/origen, JSON inválido, zona no permitida, registro no A o nombre distinto, conflicto de revisión, baja sin proveedor y 410 endpoint_retired sin mutación para target:null antiguo. Comprobar cuerpos y Content-Type JSON.

### Implementación

- [x] T009 [US1] Implementar altas, bajas, reactivación y bloqueo por generación en `internal/store/sync.go`; actualizar colección y revisión en una transacción, conservar resultados en alta idéntica, exigir revisión de colección al confirmar altas, exigir generación para baja/reactivación y no reutilizar IDs ni recrear filas mediante resultados tardíos.
- [x] T010 [US1] Sustituir SetTarget por operaciones individuales en `internal/syncer/service.go`: validar remotamente antes de guardar, comprobar revisión de integración y colección al confirmar bajo gate, no llamar a Cloudflare para bajas y notificar al worker sin forzar un ciclo completo por cada alta.
- [x] T011 [US1] Adaptar `internal/store/cloudflare.go` y `internal/store/cloudflare_test.go` a la colección: invalidar solo destinos de zonas retiradas, mantener bloqueos hasta selección explícita, conservar evidencia al revalidar metadatos y descartar evidencia incompatible al cambiar credencial/alcance; preservar nonce, cifrado y advertencia de edición no demostrada.
- [x] T012 [US1] Implementar `/api/dashboard/targets/add` y `/api/dashboard/targets/remove` y retirar el reemplazo singular en `internal/web/router.go` e `internal/web/sync_target.go`; mantener middleware de sesión/origen, límites de cuerpo y rechazo de campos desconocidos; devolver estados y respuestas de `contracts/http.md`.
- [x] T013 [US1] Exponer `collection_revision` y `targets[]` con zona, nombre, generación y disponibilidad desde `internal/web/dashboard_data.go`; listar toda la vigilancia independientemente del catálogo DNS paginado y devolver arrays vacíos cuando corresponda, sin seguir leyendo el destino singular.
- [x] T014 [US1] Adaptar `web/templates/dashboard.html` y `web/static/dashboard.js` a una sección de destinos vigilados y acciones individuales de Vigilar/Quitar/Revalidar; cruzar catálogo por zona-registro, conservar otras filas tras errores, recargar ante conflictos sin reenviar intenciones antiguas y usar texto escapado para nombres externos. Dejar las acciones manuales para US3.
- [x] T015 [US1] Ejecutar los casos T007–T008 y el escenario de colección de `specs/004-vigilar-varios-dominios/quickstart.md`; registrar resultados y límites en `specs/004-vigilar-varios-dominios/validation.md`, incluida retirada/reapertura del destino migrado y operaciones desde dos clientes desactualizados.

**Punto de control**: US1 entrega gestión persistente de la colección. No anunciar sincronización múltiple completa hasta terminar US2.

## Fase 4 — US2: Sincronizar todos los dominios (P1)

**Objetivo**: un ciclo comprueba todos los destinos elegibles con una IPv4 común y fallos aislados.

**Prueba independiente**: ciclo con coincidencia, diferencia, error y un destino válido posterior; una sola detección de IP, escrituras solo donde corresponde y continuidad tras errores.

### Pruebas de aceptación y regresión

- [x] T016 [P] [US2] Ampliar `internal/syncer/worker_test.go` con ciclo mixto multizona, una detección de IPv4 por ciclo, cero escrituras para IP inválida/coincidente, conservación de campos DNS, error sin detener destinos posteriores, timeouts por destino, Retry-After sin insistencia remota y recuperación en ciclos siguientes; usar dobles y barreras sin sleeps de duración real del intervalo.
- [x] T017 [P] [US2] Añadir pruebas de persistencia de ciclos/resultados en `internal/store/multi_targets_test.go`: guardado condicionado por generación/integración, clasificación periódica separada, progreso coherente y ciclo running marcado interrupted tras reapertura; no restaurar destinos mediante resultados tardíos.

### Implementación

- [x] T018 [US2] Implementar inicio, progreso, cierre y recuperación de ciclo y guardado condicional de resultados en `internal/store/sync.go`; asignar cycle_id monotónico, conservar last_periodic_cycle_id y la clasificación periódica por destino, sin historial ilimitado; contabilizar fallos comunes y bloqueos sin inventar éxitos.
- [x] T019 [US2] Separar detección de IP del trabajo por registro en `internal/syncer/check.go`: IPv4 común con timeout de cinco segundos, instantánea estable de generaciones y timeout de 25 segundos por destino, sin presupuesto global de 25 segundos; continuar después de errores individuales y no escribir si falla la IP común.
- [x] T020 [US2] Revalidar cada escritura en `internal/syncer/check.go` bajo el gate compartido con bajas/cambios de integración: generación, nombre, nonce y zona autorizada vigentes; liberar entre destinos, sin transacción SQL durante red, y conservar escritura solo de contenido, sanitización de errores y distinción write_unconfirmed.
- [x] T021 [US2] Adaptar `internal/syncer/worker.go` a la colección y a un único ciclo activo: arranque/transición sin elegibles→con elegibles, altas durante ciclo atendidas en el siguiente, intervalo contado desde fin, último intervalo confirmado, espera si todos están bloqueados, cancelación al cerrar y ausencia de acumulación de ticks; no reiniciar ciclos por cada alta.
- [x] T022 [US2] Adaptar `internal/web/dashboard_data.go` y `web/static/dashboard.js` para mostrar el último resultado real por destino y su fecha/cycle_id; distinguir resultados anteriores de la ejecución actual y fallos comunes sin éxito global ficticio, manteniendo visible el resto de destinos cuando uno falla.
- [x] T023 [US2] Ampliar `internal/syncer/worker_test.go` con barreras para baja antes/después de empezar PATCH, sustitución de integración, retirar/recrear identidad, altas durante ciclo, cambios sucesivos de intervalo y duraciones superiores al intervalo; demostrar cero nuevas escrituras incompatibles y que otros destinos continúan.
- [x] T024 [US2] Ejecutar T016–T017/T023 y los escenarios de sincronización, temporización y carreras de `specs/004-vigilar-varios-dominios/quickstart.md`; actualizar `specs/004-vigilar-varios-dominios/validation.md` con evidencia de un máximo de un ciclo activo, errores aislados y cero escrituras tras baja confirmada.

**Punto de control**: US1+US2 forman el MVP funcional de vigilancia y sincronización múltiple automática.

## Fase 5 — US3: Consultar resultados y adelantar una sincronización (P2)

**Objetivo**: resumen coherente y comprobación manual por identidad, con una única petición pendiente.

**Prueba independiente**: solicitar uno de dos destinos, comprobar queued/running y su resultado sin actuar sobre el otro; una solicitud obsoleta no sigue una selección nueva y un ciclo manual no altera la clasificación periódica global.

### Pruebas de aceptación y regresión

- [x] T025 [P] [US3] Ampliar `internal/syncer/manual_test.go` para identidad completa y generación, agrupación del mismo destino, manual_busy para otro, petición durante ciclo, cancelación lógica por retirada/recreación, una nueva detección de IP y reinicio de espera tras terminar sin solapar ciclos.
- [x] T026 [P] [US3] Ampliar `internal/web/dashboard_test.go` con múltiples zonas, resultados mixtos/antiguos, altas posteriores al ciclo, bloqueados, cambios de integración, cola y ciclo manual; comprobar la igualdad watched_count=synced_count+error_count+pending_count, contadores no negativos y JSON sin campos target/sync singulares.

### Implementación

- [x] T027 [US3] Cambiar la cola de `internal/syncer/manual.go` a zona-registro-generación con estados queued/running; agrupar repetidos, rechazar otro destino con manual_busy sin reemplazarlo, validar vigencia antes de ejecutar y no persistir peticiones pendientes al reiniciar.
- [x] T028 [US3] Integrar ejecución manual de un único destino en `internal/syncer/worker.go` usando el mismo bucle y funciones de comprobación, sin alterar last_periodic_cycle_id ni clasificaciones periódicas; ejecutar cola tras ciclo activo, aplicar intervalo vigente al terminar y descartar solicitudes obsoletas.
- [x] T029 [US3] Actualizar `/api/dashboard/sync` y manejo de errores en `internal/web/sync_target.go`, con pruebas en `internal/web/sync_now_test.go`: 202 para aceptación/agrupación, 409 manual_busy/conflict/target_unavailable según contrato y ninguna escritura atribuida a una selección obsoleta.
- [x] T030 [US3] Completar snapshot y contadores del resumen en `internal/web/dashboard_data.go`: targets individuales, cycle con progreso, errores y pendientes incluidos bloqueados, referencia al último ciclo periódico compatible e IP/fechas reales; los resultados manuales recientes no convierten los otros destinos en sincronizados.
- [x] T031 [US3] Completar `web/templates/dashboard.html`, `web/static/dashboard.js` e `internal/web/dashboard.go` con Sincronizar ahora por registro, progreso queued/running, motivo y fecha individual, resumen de errores y etiqueta Pendientes de comprobación; manejar manual_busy/conflict recargando datos y mantener filtros/paginación del catálogo independientes.
- [x] T032 [US3] Ejecutar T025–T026/T029 y los escenarios de panel/manual de `specs/004-vigilar-varios-dominios/quickstart.md`; registrar en `specs/004-vigilar-varios-dominios/validation.md` un resultado mixto, comprobación exclusiva del destino solicitado y rechazo de peticiones antiguas.

**Punto de control**: todas las historias completas y verificadas individualmente.

## Fase 6 — Integración y validación transversal

- [x] T033 [P] Actualizar `README.md` con vigilancia múltiple, intervalo común, acciones por registro, limitaciones, migración y copia/restauración consistente; no recomendar ejecutar el binario antiguo sobre la base migrada ni incluir secretos.
- [x] T034 Adaptar cualquier fixture/expectativa singular restante en `internal/store/sync_test.go`, `internal/store/cloudflare_test.go`, `internal/web/dashboard_test.go`, `internal/web/sync_target_test.go`, `internal/syncer/worker_test.go` y `internal/syncer/manual_test.go`; buscar consumidores de Target/TargetRevision únicos y sync_result id=1 para asegurar que la lógica activa ya no usa las estructuras heredadas, sin eliminar regresiones de seguridad.
- [x] T035 Ejecutar desde la raíz go test ./..., go test -race ./..., go vet ./..., sh scripts/check-coverage.sh y npm run build:css; corregir fallos dentro del alcance, mantener cobertura global mínima del 80 % y registrar comandos, resultados y límites en `specs/004-vigilar-varios-dominios/validation.md`.
- [ ] T036 Ejecutar la validación de extremo a extremo de `specs/004-vigilar-varios-dominios/quickstart.md`, incluidas páginas HTML, JSON, filtros, nombres externos escapados, sesión/origen, panel antiguo 410 y caso de un solo destino; cerrar la matriz FR/SC en `specs/004-vigilar-varios-dominios/validation.md` y comprobar git diff --check. Cualquier escenario no ejecutable debe quedar explícitamente pendiente, no aprobado.

## Dependencias y orden

```text
T001 → T002 → T003 → T004 → T005 → T006
                                     ↓
US1: (T007 || T008) → T009 → T010 → T011 → T012 → T013 → T014 → T015
                                                                        ↓
US2: (T016 || T017) → T018 → T019 → T020 → T021 → T022 → T023 → T024
                                                                        ↓
US3: (T025 || T026) → T027 → T028 → T029 → T030 → T031 → T032
                                                                        ↓
Final: (T033 || T034) → T035 → T036
```

Las pruebas se definen antes de implementar su comportamiento y se comprueba que detectan la ausencia de la funcionalidad; los pasos de ejecución cierran cada historia. T011 depende de T009–T010. T012 depende de T010–T011. T018 precede a la persistencia usada por T019–T021. T028 depende de T027 y del ciclo US2. T030 depende de la clasificación periódica de T018 y del estado manual. T034 se hace después de todas las historias; T035 espera también T033.

Las historias tienen dependencias reales: US2 utiliza la selección US1, y US3 utiliza los ciclos/resultados US2. La prueba independiente verifica el valor de cada incremento sobre sus fundamentos; no significa implementar las tres historias en paralelo ni desplegar versiones intermedias incompletas.

## Ejemplos de trabajo paralelo

- **US1**: T007 (persistencia) y T008 (contratos web), después de T006; escriben archivos distintos.
- **US2**: T016 (worker) y T017 (persistencia de ciclos), después de T015 y con los modelos comunes disponibles.
- **US3**: T025 (cola manual) y T026 (dashboard), después de T024.
- **Transversal**: T033 (README) y T034 (ajuste final de pruebas), después de T032.

Los pares son oportunidades de organización, no agentes ya ejecutados. No paralelizar tareas que editan el mismo archivo ni consumidores cuyo contrato aún cambie.

## Trazabilidad

| Requisito / criterio | Tareas principales |
| --- | --- |
| FR-001, FR-002; SC-001 | T007–T015 |
| FR-003; SC-004 | T002–T006, T015 |
| FR-004 | T008–T012 |
| FR-005, FR-006 | T016, T019, T021, T023–T024 |
| FR-007, FR-008; SC-002 | T016–T020, T022–T024 |
| FR-009; SC-003 | T019–T020, T023–T024 |
| FR-010; SC-006 | T013–T014, T022, T026, T030–T032 |
| FR-011 | T025, T027–T029, T031–T032 |
| FR-012 | T009–T011, T019–T020 |
| FR-013; SC-005 | T007, T009–T010, T015, T023 |
| FR-014 | T008, T011, T020, T029, T036 |
| Todos los FR/SC: integración | T033–T036 |

## Estrategia de entrega

Primero completar fundamentos y US1 para comprobar migración y gestión de colección. A continuación terminar US2: este es el MVP que satisface la vigilancia automática de varios dominios. Completar US3 para entregar todo el alcance especificado. Mantener todos los cambios reversibles y marcar tareas completadas solo con evidencia real.

Después de generar estas tareas, el siguiente paso es analizar la coherencia de spec, plan y tasks antes de implementar. Después de implementar corresponde comprobar convergencia. Las revisiones de código y seguridad previas a una PR siguen la puerta de `AGENTS.md`; no se declaran realizadas en este documento. Crear commits, publicar PR o desplegar requiere autorización independiente.
