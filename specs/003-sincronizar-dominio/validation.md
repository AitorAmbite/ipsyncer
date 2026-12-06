# Validación — Sincronización de un dominio

## Línea base

Pasaron la compilación de Tailwind y las pruebas existentes de `internal/web` y `cmd/ipsyncer` antes de implementar. La lista de calidad tenía 16 de 16 puntos completos. El análisis documental encontró tareas para los nueve requisitos y los cuatro criterios de éxito, sin incoherencias que bloquearan la implementación.

## Comprobaciones de implementación

| Criterio | Evidencia |
| --- | --- |
| SC-001. Destino e intervalo persistentes | `TestSyncMigrationPreservesExistingRowsAndInterval`, `TestSettingsValidatesAndPersistsInterval` y `TestDNSCatalogAndTargetUseZoneAndRecordIdentity`. La prueba de navegador verificó el cambio y la recarga del intervalo contra el servidor local y luego restauró su valor. |
| SC-002. Escritura condicionada al cambio de IPv4 | `TestSynchronizationDecisionAndResult`. El transporte confirmó un único PATCH con solo `content`, y cero escrituras para IPv4 coincidente o inválida. |
| SC-003. Relanzamiento sin solapamiento | `TestWorkerAppliesLatestIntervalWithoutOverlapping`. Se comprobaron tres guardados durante un ciclo, vuelta al valor original, guardado sin cambios y cambio durante la espera. |
| SC-004. Resultado real y recuperación | `TestSynchronizationDecisionAndResult` y `TestDNSCatalogAndTargetUseZoneAndRecordIdentity`. Cubren denegación, error temporal, escritura sin confirmación y destino desaparecido o fuera del alcance. |
| Concurrencia y cierre | `TestPendingSelectionCannotRestoreClearedTarget`, `TestTargetClearedDuringReadPreventsWrite` y `TestRunStopsWorkerWhenHTTPServeFails`. |
| Identidad del registro | `TestUpdateContentRequiresMatchingNameInResponse` comprueba que una respuesta de un registro renombrado no se acredita como una escritura del nombre seleccionado. |

Firefox en modo automatizado comprobó sesión, navegación, panel sin destino, guardado y recarga de Ajustes contra IpSyncer. Con respuestas simuladas en el navegador también verificó paginación, selección, presentación del resultado y retirada. Los recorridos que escriben DNS se verificaron con transporte simulado. No se usaron credenciales de Cloudflare reales ni se modificaron zonas externas.

La revisión independiente de seguridad detectó una selección pendiente que podía restablecer un destino retirado y una confirmación atribuida incorrectamente si el registro cambiaba de nombre fuera de IpSyncer. Ambos casos tienen una corrección y pruebas de regresión. Las modificaciones externas entre una lectura y el PATCH están fuera de la exclusión que coordina los cambios locales.

## Controles de integración

- Compilación de Tailwind y sintaxis de JavaScript correctas.
- `go test ./...` y `go vet ./...` correctos.
- Cobertura global **89,14 %** (1.010 de 1.133 sentencias) con `scripts/check-coverage.sh`.
- `go test -race ./...` correcto.

## Comprobación manual

- `TestManualSyncQueuesOnceWithoutWaitingForInterval` verifica la ejecución durante la espera y después de un ciclo retenido, el agrupamiento de solicitudes y el respeto del intervalo guardado.
- `TestQueuedManualSyncDoesNotTransferToReplacementTarget` verifica que una solicitud pendiente no se aplica a otro destino.
- `TestSyncNowRequiresSessionOriginAndCurrentTarget` verifica sesión, origen, destino válido y rechazo de una revisión obsoleta aun con los mismos IDs. Esta última comprobación cubre el hallazgo de la revisión de seguridad.
- Firefox verificó que el botón está deshabilitado sin destino en el servidor local y comprobó los estados en cola, en curso y sin cambios con respuestas simuladas.
- Pasaron `go test ./...`, `go vet ./...`, la detección de carreras de los casos nuevos y el control de cobertura global, que alcanzó **89,32 %** (1.062 de 1.189 sentencias).
