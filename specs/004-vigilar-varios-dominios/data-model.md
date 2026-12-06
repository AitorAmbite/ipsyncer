# Modelo de datos — Vigilancia múltiple

## Configuración global

`sync_config` mantiene `interval_minutes` y `schedule_revision`. Añadir una revisión de colección en una tabla de metadatos singleton para evitar ALTER repetidos en los scripts idempotentes. `schedule_revision` cambia al modificar intervalo; los cambios de colección se notifican al worker y este determina si pasa de cero elegibles a alguno. No reiniciar todos los ciclos por cada alta.

## Destino vigilado: sync_targets

- `id`: entero generado monotónico, no reutilizable (generación pública `target_revision`).
- `zone_id`, `record_id`: identificadores Cloudflare validados; restricción UNIQUE conjunta.
- `record_name`: nombre confirmado por Cloudflare, obligatorio.
- `invalid_reason`: vacío, `zone_out_of_scope` o `record_unavailable`.

La identidad por generación distingue una selección de otra posterior de la misma pareja. No cambiar el nombre silenciosamente. Revalidar explícitamente un destino bloqueado exige la generación actual y crea una generación nueva; la selección anterior deja de ser válida. El alta repetida de un destino activo con igual nombre es idempotente y conserva resultados. Una petición antigua de alta falla por revisión de colección.

Transiciones: no vigilado → activo tras validación y guardado; activo → bloqueado al perder registro o alcance; activo/bloqueado → no vigilado al retirar. Un bloqueo no elimina la selección. Volver a autorizar una zona requiere selección explícita para reactivar el destino bloqueado. Errores temporales o rate limit no bloquean permanentemente.

## Metadatos de vigilancia

Singleton con `collection_revision`, contador de ciclos y marcador de migración en tabla de versiones. Aumentar revisión por alta, baja o cambio de generación/validez; no por cada resultado. Mutaciones de destinos y revisión se confirman en una misma transacción.

## Último resultado por destino: sync_target_results

- `target_id`: generación de selección, única; borrar resultado al retirar destino dentro de la misma transacción (sin depender de foreign_keys implícito).
- `cloudflare_version`: versión vigente de integración, con semántica de revalidación conservada.
- `cycle_id`: identificador monotónico del ciclo que produjo el resultado.
- `checked_at`: instante UTC RFC3339Nano.
- `public_ip`: IPv4 observada o vacío si falla detección.
- `status`: `unchanged`, `updated`, `error`.
- `reason`: código controlado; nunca respuestas crudas ni credenciales.
- `periodic_cycle_id`, `periodic_status`, `periodic_cloudflare_version`: clasificación del último ciclo periódico del destino; las comprobaciones manuales no sobrescriben estos campos. Se comparan con el identificador periódico global para calcular totales sin conservar un historial.

Guardar solo si sigue existiendo la misma generación y la integración compatible sigue vigente. Un resultado tardío no recrea un destino. Revalidaciones diagnósticas pueden trasladar resultados a la nueva versión como hoy; sustituir token o alcance invalida la evidencia anterior para el resumen actual.

## Ciclo

Un singleton persistente guarda el último `cycle_id`, tipo `periodic`/`manual`, inicio, fin opcional, estado `running`/`completed`/`interrupted` y generaciones incluidas. Conserva además `last_periodic_cycle_id`, que solo avanza al comenzar un ciclo periódico y sirve de referencia a los contadores. La lista se toma al comenzar; no añade altas posteriores. Actualizar estado del ciclo y resultado individual transaccionalmente cuando corresponda. Al arrancar, marcar interrumpido un ciclo que quedó running; no interpretar sus pendientes como éxitos. No se conserva historial de ciclos.

Progreso y cola manual viven en el único Service; las respuestas se construyen leyendo una instantánea coherente de metadatos y resultados. Una cola contiene zona, registro, generación y estado queued/running. Al reiniciar no se reanuda una petición manual pendiente.

## Migración 004

Dentro de la transacción de `migrate`: crear estructuras y tabla de versiones; si 004 no está aplicada, copiar el destino no nulo, su motivo de bloqueo y resultado solo cuando coincidan revisión e integración. Conservar el intervalo y sus revisiones. Marcar 004 antes de confirmar. Fallo implica rollback completo; reapertura no vuelve a importar el destino ni resultados heredados. Columnas y tabla singulares quedan obsoletas y sin lecturas ni escrituras de negocio; adaptar también `store/cloudflare.go`.

## Invariantes

Una pareja zona-registro aparece como máximo una vez. No hay resultados atribuidos a otra generación. Todos los cambios confirmados son atómicos. No se mantiene una transacción SQL abierta durante HTTP. Una baja o cambio de integración comparte gate con cada escritura remota; su confirmación impide escrituras posteriores incompatibles.
