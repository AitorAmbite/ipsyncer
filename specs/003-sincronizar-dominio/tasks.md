# Tareas de implementación — Sincronización de un dominio

**Diseño** [Especificación](spec.md), [plan](plan.md), [investigación](research.md), [modelo de datos](data-model.md), [contratos HTTP](contracts/http.md) y [guía de validación](quickstart.md).

**Organización** Las tres historias tienen prioridad P1. `[P]` indica tareas que pueden avanzar en paralelo con las indicadas en los ejemplos, una vez completadas sus dependencias y sin editar los mismos archivos.

## Fase 1. Preparación

- [x] T001 Establecer la línea base con la compilación de estilos de `package.json`, las pruebas existentes de `internal/web/dashboard_test.go`, `internal/web/cloudflare_test.go` y `cmd/ipsyncer/main_test.go`. Registrar el resultado y los fallos preexistentes en `specs/003-sincronizar-dominio/validation.md`. Usar SQLite temporal y preservar el trabajo local previo.

## Fase 2. Fundamentos compartidos

- [x] T002 [P] Añadir `internal/store/migrations/003_sync.sql` y cargarla de forma aditiva, idempotente y transaccional en `internal/store/sqlite.go`. Crear la configuración de una fila con `id = 1` e `interval_minutes` como «Entero positivo representable como minutos en `time.Duration`. Valor inicial 5». Para `zone_id`, `record_id` y `record_name`, exigir «Los tres presentes o los tres vacíos». Incorporar el bloqueo de destino y las dos revisiones del modelo. Crear espacio para un único resultado asociado con `target_revision` y `cloudflare_version` y conservar usuarios y Cloudflare al migrar. Depende de T001.
- [x] T003 [P] Preparar en `internal/cloudflare/client.go` el transporte reutilizable para GET y PATCH con el host fijo, el Bearer en cabecera, cancelación, límite existente de respuesta y redirecciones desactivadas. Conservar la conducta de los endpoints de incorporación. Separar ausencia confirmada, acceso rechazado, límite del proveedor y fallo temporal para las operaciones de DNS. Depende de T001.
- [x] T004 Implementar en `internal/store/sync.go` las lecturas y guardados de configuración, destino y resultado. Calcular el límite antes de convertir minutos, actualizar solo los campos propios de cada operación y conservar la revisión del destino al cambiar solo el intervalo. Aplicar las causas de bloqueo «Vacío, `zone_out_of_scope` o `record_unavailable`». Persistir el resultado con las revisiones vigentes, fecha UTC, IPv4 validada o ausente, estado `unchanged`, `updated` o `error` y una causa local. Rechazar resultados obsoletos y derivar la espera de la configuración. Depende de T002.
- [x] T005 Crear en `internal/syncer/service.go` la coordinación compartida por el worker y la aplicación web. La exclusión serializa el envío de un PATCH y la confirmación de los cambios de destino, credencial o alcance. Dejar fuera las lecturas remotas previas y el guardado de intervalo. Publicar avisos sin valor y con capacidad uno después de los commits efectivos. Respetar cancelación y evitar mantener transacciones SQLite durante llamadas HTTP. Depende de T003 y T004.

## Fase 3. US1 — Elegir el registro del dominio (P1)

**Objetivo** Elegir o quitar un único registro A de una zona guardada y recuperar la selección al recargar o reiniciar.

**Prueba independiente** Con una integración de pruebas, buscar dos registros con el mismo nombre en zonas distintas, elegir uno por sus IDs, recargar, cambiarlo y quitarlo. Confirmar que una selección inválida o fallida no sustituye la anterior.

- [x] T006 [P] [US1] Implementar `ListRecords` y lectura por identidad en `internal/cloudflare/records.go`. Listar solo tipo A, con una zona guardada por consulta, búsqueda opcional por nombre y páginas de hasta 50 registros. Validar identificadores, forma de la respuesta y metadatos de paginación. Diferenciar 404 confirmado de 403, 429 y fallos temporales. Depende de T003 y T005.
- [x] T007 [P] [US1] Preparar los controles y mensajes de estado de `web/templates/dashboard.html` para filtro de zona, búsqueda, paginación, vigilar y quitar destino. Reutilizar el diseño del panel y los estados accesibles de carga, error y vacío. Depende de T005.
- [x] T008 [US1] Integrar en `internal/store/cloudflare.go`, `internal/web/cloudflare.go` e `internal/syncer/service.go` la sustitución o revalidación de la integración con la exclusión de escrituras. Si una sustitución excluye la zona del destino, registrar `zone_out_of_scope` en la misma transacción, conservar la identidad bloqueada e invalidar el resultado anterior. Avisar al worker después de una sustitución efectiva. Mantener el contrato de Cloudflare y el cifrado vigentes. Depende de T004 y T005.
- [x] T009 [US1] Implementar en `internal/web/sync_target.go`, `internal/web/dashboard.go`, `internal/web/dashboard_data.go` e `internal/web/router.go` el catálogo protegido, el guardado de objetivo y los metadatos adicionales del resumen local. Validar los IDs, la pertenencia a una zona guardada y el detalle del registro A. Obtener el nombre del proveedor y comprobar su versión al guardar. Distinguir `target` ausente de `target: null`, reutilizar sesión, límite JSON, origen, errores y `no-store`. Conservar la forma exacta del resumen sin configuración. Depende de T006 y T008.
- [x] T010 [US1] Conectar en `web/static/dashboard.js` la búsqueda, paginación, selección y retirada. Renderizar con texto, descartar lecturas obsoletas, mostrar el destino guardado aunque falle el catálogo y confirmar en pantalla solo lo que devolvió el guardado. Asociar el registro por zona e ID y reservar la redirección al login para 401 de IpSyncer. Depende de T007 y T009.
- [x] T011 [US1] Verificar en `internal/web/dashboard_test.go`, `internal/web/sync_target_test.go` y `internal/store/sync_test.go` la compatibilidad del resumen, la migración de SQLite existente, la persistencia, la separación de zonas con nombres duplicados, el rechazo de registros inexistentes y el guardado autenticado. Comprobar origen inválido, conflicto con la integración y que quitar el destino funciona sin token disponible. Registrar el recorrido de US1 en `specs/003-sincronizar-dominio/validation.md`. Depende de T010.

## Fase 4. US2 — Sincronizar la IP pública (P1)

**Objetivo** Sincronizar el contenido del registro elegido con la IPv4 pública y mostrar el resultado real del ciclo.

**Prueba independiente** Con un destino guardado, iniciar el worker con transportes controlados y comprobar una IP igual, una distinta y una detección fallida. Confirmar el número de escrituras y el estado del panel en cada caso.

- [x] T012 [P] [US2] Implementar en `internal/syncer/public_ip.go` la consulta HTTPS a ipify sin credenciales ni redirecciones, con plazo y cuerpo acotados. Aceptar una única IPv4 pública y rechazar IPv6, espacios internos, datos extra y rangos no públicos. Permitir un transporte controlado en las pruebas. Depende de T005.
- [x] T013 [P] [US2] Implementar en `internal/cloudflare/records.go` la actualización por PATCH de la pareja de IDs, con `content` como único campo. Comprobar que la respuesta satisfactoria corresponde al registro y al contenido solicitado. Mantener separados la denegación, el límite con `Retry-After` válido y un resultado sin confirmación. Depende de T003 y T006.
- [x] T014 [US2] Implementar el ciclo en `internal/syncer/check.go` con un plazo total de 25 segundos. Leer IPv4 y registro vigentes, omitir PATCH si coinciden y comprobar de nuevo versiones y alcance bajo la exclusión antes de escribir. Bloquear el destino si el registro ha desaparecido de forma confirmada o deja de ser A. Mantener el destino ante fallos transitorios; asociar el resultado a las revisiones vigentes sin convertir la lectura en prueba de escritura. Depende de T004, T005, T008, T012 y T013.
- [x] T015 [US2] Implementar en `internal/syncer/worker.go` la única goroutine y el temporizador de un disparo. Leer SQLite desde el arranque, comprobar al activarse y esperar el intervalo desde el final de cada ciclo. Al recibir avisos, cargar el último commit y descartar esperas anteriores y avisos repetidos. Esperar una configuración válida si falta o se bloquea el destino. Evitar llamadas mientras el proveedor indique una espera vigente y conservar la programación. Depende de T005 y T014.
- [x] T016 [US2] Integrar el inicio y cierre del worker en `cmd/ipsyncer/main.go` y su servicio compartido en `internal/web/router.go`. Arrancarlo tras abrir SQLite y obtener el listener. Cancelar las solicitudes y esperar su salida antes de cerrar SQLite, incluso si falla el servidor HTTP. Depende de T009 y T015.
- [x] T017 [US2] Mostrar estado, motivo, IPv4 y última comprobación en `internal/web/dashboard_data.go`, `internal/web/dashboard.go`, `web/templates/dashboard.html` y `web/static/dashboard.js`. Derivar métricas de los datos disponibles, mantener visible el resumen local si falla el catálogo y permitir consultar el último resultado sin volver a listar registros. Mantener separado el diagnóstico de incorporación del token. Depende de T010, T014 y T016.
- [x] T018 [US2] Validar en `internal/syncer/worker_test.go`, `internal/cloudflare/records_test.go` y `cmd/ipsyncer/main_test.go` el arranque inmediato, cero escrituras para IP igual o inválida, PATCH de solo contenido para IP distinta y recuperación tras errores. Cubrir destino sustituido durante la lectura, desaparición confirmada, respuesta de escritura ambigua y apagado en espera o con una consulta en curso. Usar transporte controlado, temporizador determinista y registrar la evidencia de SC-002 y SC-004 en `specs/003-sincronizar-dominio/validation.md`. Depende de T016 y T017.

## Fase 5. US3 — Cambiar el intervalo desde Ajustes (P1)

**Objetivo** Cambiar la frecuencia sin reiniciar IpSyncer y aplicar el último valor guardado cuando el worker quede libre.

**Prueba independiente** Guardar una nueva frecuencia durante una espera y confirmar tres cambios durante un ciclo retenido. Verificar que la primera comprobación posterior usa la última frecuencia confirmada, sin ciclos solapados.

- [x] T019 [P] [US3] Crear `web/templates/settings.html` y añadir Ajustes al menú común de `web/templates/layout.html`. Presentar el intervalo en minutos, su valor guardado y mensajes accesibles de guardado y error con el diseño existente. Depende de T005.
- [x] T020 [US3] Implementar en `internal/web/settings.go`, `internal/web/router.go` e `internal/syncer/service.go` la página protegida y GET/POST `/api/settings`. Aceptar solo un entero JSON positivo representable como minutos, devolver el valor confirmado y avisar al worker únicamente después de un cambio efectivo guardado. Mantener la programación ante rechazo, fallo de persistencia o guardado sin cambios. Depende de T016.
- [x] T021 [US3] Conectar la carga y el guardado desde `web/static/settings.js` y registrar el recurso estático en `internal/web/router.go`. Mostrar el valor confirmado, gestionar el 401 de la sesión y dejar visible el valor vigente ante un error. Depende de T019 y T020.
- [x] T022 [US3] Verificar en `internal/web/settings_test.go` e `internal/syncer/worker_test.go` el valor inicial, validación de límites, origen, sesión, guardados sin cambio y persistencia tras reiniciar. Usar un temporizador controlado para comprobar relanzamiento durante la espera, tres cambios efectivos durante un ciclo y un caso que vuelve al valor original. Confirmar un máximo de un ciclo activo y registrar SC-001 y SC-003 en `specs/003-sincronizar-dominio/validation.md`. Depende de T018 y T021.

## Fase 6. Documentación y validación integrada

- [x] T023 Actualizar `README.md` con selección del registro, Ajustes, valor inicial, reinicio del worker, proveedor IPv4, persistencia en Docker y significado de los estados. Mantener la distinción entre validación del token y sincronización. Depende de T017 y T021.
- [x] T024 Ejecutar la compilación de `package.json`, las pruebas Go, `go vet`, la comprobación de carreras y la cobertura exigida por `scripts/check-coverage.sh`. Ejecutar los recorridos reproducibles de `specs/003-sincronizar-dominio/quickstart.md` y registrar en `specs/003-sincronizar-dominio/validation.md` qué se probó con simulaciones, navegador y servicios reales. Depende de T011, T018, T022 y T023.

- [x] T025 Añadir **Sincronizar ahora** en `web/templates/dashboard.html` y `web/static/dashboard.js`. Proteger la solicitud en `internal/web/sync_target.go`, vincularla al destino y revisión que ve el administrador, mostrar progreso y ejecutar la comprobación con el worker existente en `internal/syncer/manual.go`. Verificar duplicados, destino obsoleto y ejecución sin esperar el siguiente intervalo en `internal/syncer/manual_test.go` e `internal/web/sync_now_test.go`. Depende de T024.

## Dependencias y orden

`Preparación → Fundamentos → US1 → US2 → US3 → Validación integrada`

US1 funciona con una integración ya guardada. US2 necesita el destino persistido de US1 y puede probarse con una configuración preparada en SQLite. US3 necesita el ciclo de vida de US2. El HTML de Ajustes puede prepararse al terminar los fundamentos. Los cambios de rutas se integran en secuencia porque comparten `internal/web/router.go`.

### Ejemplos de trabajo paralelo

- **Fundamentos.** T002 trabaja en la migración SQLite y T003 en el transporte de Cloudflare. Ninguna edita los archivos de la otra.
- **US1.** T006 y T007 avanzan sobre el cliente DNS y el HTML respectivamente. T009 integra el catálogo tras T006 y T008.
- **US2.** T012 comprueba IPv4 pública y T013 añade PATCH. T014 integra ambas operaciones.
- **US3.** T019 prepara el formulario y la navegación mientras T020 conecta el guardado y el aviso al worker. T021 une las dos partes.

## Estrategia de implementación

El primer incremento demostrable es US1, con selección persistente y catálogo paginado. US2 lo convierte en un sincronizador operativo con el intervalo inicial. US3 completa el alcance solicitado al permitir cambiar la frecuencia en caliente. La validación integrada comprueba el recorrido completo y los casos de carrera.

## Trazabilidad

| Requisito o criterio | Tareas |
| --- | --- |
| FR-001, FR-002 | T002, T004, T006–T011, T014 |
| FR-003 | T002, T004, T019–T022 |
| FR-004 | T014–T016, T018 |
| FR-005, FR-006 | T004, T005, T015, T016, T020, T022 |
| FR-007 | T003, T006, T012–T014, T018 |
| FR-008, FR-009 | T004, T014, T015, T017, T018 |
| FR-010 | T025 |
| SC-001 | T011, T022, T024 |
| SC-002, SC-004 | T018, T024 |
| SC-003 | T022, T024 |
