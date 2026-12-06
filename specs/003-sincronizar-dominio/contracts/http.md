# Contratos HTTP

Las páginas usan HTML y las operaciones de datos usan JSON con `Cache-Control: no-store`. Reutilizar la sesión de administrador y el formato de error `{"error":{"code":"…","message":"…"}}`. Los POST aplican `jsonPost` y `readJSON`, con origen autorizado, cuerpo de hasta 4 KiB y rechazo de campos desconocidos. Las páginas redirigen al login si no hay sesión. Las API devuelven 401 para una sesión local ausente o inválida.

## Superficie web

| Método y ruta | Entrada | Resultado |
| --- | --- | --- |
| GET `/dashboard` | Cookie de sesión | HTML de Registros DNS con selección de destino y acceso a Ajustes. |
| GET `/api/dashboard` | Cookie de sesión | Resumen local. Conserva campos, tipos y respuesta vacía del contrato existente. Añade `target`, `sync` y `zones` cuando hay datos de sincronización o integración. |
| GET `/api/dashboard/records` | `zone_id` requerido, `page` entero positivo con valor inicial 1 y `q` opcional para buscar por nombre | Una página de registros A de una zona seleccionada, con `records`, `page` y `total_pages`. Una zona vacía devuelve una lista vacía. |
| POST `/api/dashboard/target` | `{"target":{"zone_id":"…","record_id":"…","expected_name":"…"}}` para seleccionar o `{"target":null}` para quitar | 200 con el `target` confirmado, o `null`. Omisión de `target`, IDs inválidos o nombre ausente devuelven 400. Si el detalle de Cloudflare ya no coincide con el nombre mostrado al seleccionar, devuelve 409 y conserva la selección anterior. |
| POST `/api/dashboard/sync` | `{"zone_id":"…","record_id":"…","target_revision":1}` con la revisión que muestra el panel | 202 `{"accepted":true}` si el worker acepta la solicitud o ya tiene una manual para el mismo destino. 409 si falta el destino, está bloqueado o cambió la revisión. |
| GET `/settings` | Cookie de sesión | HTML de Ajustes con campo de intervalo y acceso a Registros DNS y Cloudflare. |
| GET `/api/settings` | Cookie de sesión | 200 con `{"interval_minutes":5}` o el último valor guardado. |
| POST `/api/settings` | Un entero JSON en `{"interval_minutes":…}` | 200 con el valor confirmado. Un entero fuera del rango representable, una fracción y un campo omitido devuelven 400. |

El catálogo pide hasta 50 registros por página y aplica búsqueda por nombre al proveedor. Los registros conservan los campos de presentación existentes y añaden `zone_id`; la selección usa la pareja `zone_id` y `id`. La interfaz permite avanzar y retroceder según los metadatos de paginación. El resumen se consulta sin tráfico al catálogo. Si el panel observa una nueva escritura confirmada del registro que muestra, refresca esa página del catálogo una vez. La métrica `watchable_count` no se calcula a partir de la longitud de una página como si representara el catálogo completo.

El resumen puede incluir `target` con `zone_id`, `record_id` y `name`; `zones` con los IDs y nombres guardados; y `sync` con `status`, fecha `checked_at` cuando exista y código de causa. Con un destino válido, `sync.target_revision` identifica la revisión vigente y `sync.manual` aparece como `queued` o `running` mientras haya una solicitud activa. Una comprobación fallida se presenta como estado dentro de un resumen HTTP 200. Un fallo de lectura del propio almacenamiento devuelve 503. El cliente muestra estado local aunque falle el catálogo remoto, renderiza el contenido como texto y descarta resultados de solicitudes obsoletas de búsqueda o paginación.

| Error de operaciones nuevas | Respuesta |
| --- | --- |
| Origen no autorizado | 403, según el middleware existente. |
| Zona fuera del alcance guardado, registro ausente o de otro tipo, versión de integración sustituida durante la selección | 409 con `target_unavailable`, `zone_out_of_scope` o `conflict`, según corresponda. |
| Falta la integración para listar o seleccionar | 409 `not_configured`. Quitar un destino sigue permitido. |
| Credencial o acceso rechazado por Cloudflare | 403 `cloudflare_access_denied`. El frontend reserva la redirección al login para 401 de IpSyncer. |
| Límite del proveedor | 429 `rate_limited`. Respetar `Retry-After` válido del proveedor antes de volver a consultarlo cuando esté presente. |
| Error temporal, de almacenamiento o de protección de la credencial | 503 con mensaje controlado. |

## Proveedores salientes

- Cloudflare usa el host fijo existente y el token cifrado guardado. El listado pide `type=A` y una página de `GET /zones/{zone_id}/dns_records`. La selección y el worker usan `GET /zones/{zone_id}/dns_records/{record_id}`. El worker usa `PATCH` a esa misma ruta con solo `{"content":"<IPv4 pública>"}`. Distinguir el 404 confirmado del rechazo de credencial, del límite y de los fallos transitorios.
- ipify recibe una petición HTTPS independiente a `https://api.ipify.org`, sin cabeceras de autenticación ni información de la zona. La respuesta debe ser una sola IPv4 pública en texto plano.
- No se añaden rutas de creación o borrado remoto de registros desde el panel. Solicitar una comprobación manual no comunica que ya se haya escrito en Cloudflare. El cambio de intervalo se confirma después del commit y nunca incluye un resultado de sincronización que todavía no haya ocurrido.
