# Contratos HTTP — Vigilancia múltiple

Todas las rutas de datos responden JSON. Mantener el formato de error existente `{ "error": { "code": "...", "message": "..." } }`, confirmado en `internal/web/middleware.go`. Las páginas `/dashboard` y `/settings` siguen siendo HTML. Mutaciones: sesión válida, origen permitido, Content-Type application/json, límites de cuerpo y rechazo de campos desconocidos existentes. Los IDs y revisiones se validan en servidor.

## GET /api/dashboard

Mantener los campos de catálogo, zonas e IP existentes; sustituir `target` y `sync` singulares por:

- `collection_revision`: revisión para confirmar altas.
- `targets`: lista completa, independiente de filtro/página DNS; cada elemento incluye `zone_id`, `zone_name` (o ID si la zona ya no está autorizada), `record_id`, `name`, `target_revision`, `status`, `reason`, `checked_at`, `public_ip`, `result_cycle_id`, `manual`.
- `cycle`: null o `{id, kind, status, started_at, finished_at, target_count, completed_count, error_count}`. status: running/completed/interrupted.
- `watched_count`: tamaño de colección, incluidos bloqueados.
- `synced_count`: destinos vigentes con éxito (`updated`/`unchanged`) en el último ciclo periódico y con integración compatible.
- `error_count`: destinos vigentes con error en ese ciclo, incluidos bloqueados evaluados como no disponibles.
- `pending_count`: resto de destinos vigentes; incluye altas posteriores y destinos sin resultado del ciclo. Representa pendientes de comprobación, no una IP diferente demostrada. Cambiar la etiqueta visual actual «Pendientes de cambio».

Contadores siempre enteros no negativos; `watched_count = synced_count + error_count + pending_count`. Antes del primer ciclo, synced/error son cero. El ciclo manual no redefine el ciclo periódico de referencia ni presenta sus resultados como una comprobación completa de todos. Para ello conservar en cada destino la clasificación del último ciclo periódico además del último resultado individual cuando el manual lo sustituya. Si la integración cambia realmente, sus resultados antiguos cuentan como pendientes. El estado individual puede mostrar un resultado manual más reciente, con su fecha e identificación.

`status` individual: waiting/unchanged/updated/error; `manual`: cadena vacía/queued/running. Un resultado anterior conserva fecha y cycle_id, no se presenta como actual. Nombres de zonas y registros se tratan como texto.

## POST /api/dashboard/targets/add

Cuerpo: `{ "zone_id": "...", "record_id": "...", "expected_name": "home.example.test", "collection_revision": 7 }`.

Validar registro A y nombre en Cloudflare y comprobar revisión de colección e integración al guardar. Responder 200 con `{ "target": {"zone_id":"...","record_id":"...","name":"...","target_revision":12}, "collection_revision":8 }`.

Repetir alta del mismo destino activo sin cambios no crea generación ni borra resultado. Una revisión obsoleta devuelve 409 conflict; el cliente recarga antes de permitir otra acción. Para reactivar un destino bloqueado, incluir además su `target_revision` actual; sin ella devolver 409 conflict. La reactivación confirmada crea generación nueva y limpia resultado incompatible.

## POST /api/dashboard/targets/remove

Cuerpo: `{ "zone_id":"...", "record_id":"...", "target_revision":12 }`.

Retirar solo la generación indicada y su resultado, sin llamar a Cloudflare. Responder 200 `{ "removed":true, "collection_revision":9 }`. Si no existe esa generación, devolver 409 conflict; nunca retirar una selección posterior del mismo registro.

## POST /api/dashboard/sync

Conservar cuerpo `{ "zone_id":"...", "record_id":"...", "target_revision":12 }`. Responder 202 `{ "accepted":true }` al aceptar o agrupar la petición para la misma generación. Otro destino ocupando el único puesto devuelve 409 `manual_busy`. Destino retirado/obsoleto devuelve 409 conflict, bloqueado 409 target_unavailable. La aceptación no equivale a escritura confirmada. La UI consulta el resumen para queued/running y resultado.

## Rutas conservadas o retiradas

`GET /api/dashboard/records`: conservar consulta por zona, búsqueda y página; el cliente cruza la pareja zona-registro con targets para marcar vigilancia. `/api/settings` conserva el intervalo y su validación.

`POST /api/dashboard/target`: retirar operación de reemplazo; responder 410 `endpoint_retired`, sin mutar ni siquiera con target:null. Un panel abierto de una versión anterior debe recargar. No se ofrece operación para vaciar la colección.

## Errores comunes

400 invalid_request; 401 unauthorized; 403 para origen rechazado o cloudflare_access_denied según helper existente; 409 conflict/not_configured/zone_out_of_scope/target_unavailable/manual_busy; 429 rate_limited con Retry-After; 503 unavailable. Mantener códigos ya existentes y sanitización. Ninguna respuesta devuelve el token.
