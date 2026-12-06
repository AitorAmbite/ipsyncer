# Validación — Vigilancia múltiple

## Alcance y coherencia

Se contrastaron spec, plan, modelo, contratos y las 36 tareas con el código existente. Los 14 requisitos funcionales y seis criterios de éxito tienen tareas asociadas. No se encontraron contradicciones bloqueantes de producto/constitución; las historias se implementaron sobre store/syncer/web existentes, sin añadir dependencias. Checklist de requisitos: 16 elementos completados, cero pendientes. No hay hooks de Spec Kit configurados.

## Evidencia automatizada

| Requisito | Evidencia |
| --- | --- |
| FR-001–004, FR-013; SC-001/004/005 | TestMultiTargetMigrationDoesNotRestoreRemovedTarget, TestMultiTargetsPreserveOtherSelectionsAndRejectStaleGeneration, TestMultiMigrationFailureRollsBackMarkerAndSelection, TestDNSCatalogAndTargetUseZoneAndRecordIdentity |
| FR-005–006 | TestWorkerAppliesLatestIntervalWithoutOverlapping, TestMultiCycleUsesOneIPAndContinuesAfterRecordFailure, TestMultiPerRecordDeadlineDoesNotStarveFollowingDestination |
| FR-007–008; SC-002 | TestSynchronizationDecisionAndResult, TestMultiCycleUsesOneIPAndContinuesAfterRecordFailure, TestMultiRateLimitDoesNotRepeatProviderRequests |
| FR-009; SC-003 | TestTargetClearedDuringReadPreventsWrite, TestPendingSelectionCannotRestoreClearedTarget, TestMultiInvalidIPProducesNoDNSRequests |
| FR-010; SC-006 | TestDashboardMixedCountersDoNotTreatManualAsGlobalSuccess, TestDashboardLatestIPFailureClearsOlderPublicIP, TestMultiMatchingReadAfterRemovalCompletesProgress |
| FR-011 | TestManualSyncQueuesOnceWithoutWaitingForInterval, TestMultiManualQueueRejectsOtherDestination, TestSyncNowRequiresSessionOriginAndCurrentTarget |
| FR-012/014 | TestDNSCatalogAndTargetUseZoneAndRecordIdentity, TestManualSyncSurvivesCredentialMetadataRevalidation |
| Ciclos interrumpidos y estado persistido | TestMultiCyclePersistenceFailureMarksInterrupted, TestCycleReopenMarksInterruptedAndManualKeepsPeriodicClassification |

Los dobles HTTP no usan credenciales ni registros reales. Las regresiones comprueban resultados, persistencia, revisiones y ausencia de escrituras indebidas. El caso de timeout espera el vencimiento real de 25 segundos del primer destino y comprueba que el siguiente tiene su propio presupuesto.

## Revisiones

Revisión independiente de código y seguridad sobre HEAD 320c6f0 y modificaciones locales, incluidos archivos nuevos. No son revisiones previas a una PR publicada.

- CODE-001: recorrido completo por cada PATCH. Corregido con LoadTarget por clave primaria.
- CODE-002: fallo de persistencia dejaba running. Corregido con cierre interrupted y regresión.
- CODE-003: retirada durante lectura coincidente dejaba progreso incompleto. Corregido ajustando total si el resultado no se aplica; regresión específica.
- CODE-004: fecha nueva podía conservar IP vieja. Corregido limpiando IP al seleccionar el resultado más reciente; regresión específica.
- Recomprobación estática: sin fallos pendientes en los hallazgos revisados. Seguridad: sin fallos detectados en el contenido inspeccionado. No se consultaron avisos de dependencias, que no cambian.

## Límites

No se ha realizado una prueba interactiva de navegador ni una actualización DNS con Cloudflare real. La validación HTML/JSON se realiza con el router real y HTTP simulado. No se afirma que estas pruebas acrediten permisos de edición de un token real. La parte manual de T036 permanece pendiente y no se marca como superada.

Las funciones antiguas de persistencia singular se conservan para las pruebas de compatibilidad; el worker, dashboard y mutaciones vigentes usan la colección. Se eliminó el handler de reemplazo y el camino singular de comprobación del servicio. No se conserva una lista persistida de generaciones del ciclo: el bucle mantiene la instantánea en memoria, persiste contadores e identidad de ciclo y marca interrupted al reiniciar; evita almacenar una segunda copia de la colección.

## Comandos

Resultados finales de pruebas, carreras, cobertura, vet, CSS y sintaxis JavaScript se registran al terminar la ejecución. El primer intento con carreras agotó 60 segundos en tests web de contraseñas; se repitió con 240 segundos. El primer build CSS carecía de dependencias; se instaló package-lock mediante npm ci y se recompiló.

### Resultado final

- Suite completa: go test ./... sin fallos; validación final de cobertura ejecutó también todos los paquetes.
- go test -race ./... -timeout 240s: salida 0; web 115,961 s y syncer 26,729 s. Las regresiones añadidas después de iniciar esa ejecución (rate limit y contadores mixtos) pasaron adicionalmente con -race en syncer/web.
- scripts/check-coverage.sh: salida 0, cobertura global 86,33 % (1232/1427 sentencias), superior al mínimo del 80 %.
- go vet ./...: salida 0.
- npm run build:css: salida 0 con Tailwind 4.3.3.
- node --check web/static/dashboard.js y git diff --check: salida 0.
- npm run tasks:html: generado el HTML actualizado de esta funcionalidad.

35 tareas marcadas completadas. T036 conserva la comprobación interactiva pendiente; no hay commits, PR, despliegues ni operaciones contra DNS real.
