# Modelo de datos y estados

## Configuración de sincronización

Una fila con `id = 1` en la tabla de configuraciones de sincronización.

| Campo | Regla |
| --- | --- |
| `interval_minutes` | Entero positivo representable como minutos en `time.Duration`. Valor inicial 5. Calcular el límite antes de convertir. |
| `zone_id`, `record_id`, `record_name` | Los tres presentes o los tres vacíos. IDs válidos de Cloudflare y nombre devuelto por el detalle de un registro A de una zona guardada. |
| `target_invalid_reason` | Vacío, `zone_out_of_scope` o `record_unavailable`. Preserva el destino seleccionado y permite mostrar por qué requiere otra selección. |
| `schedule_revision` | Aumenta por cada cambio efectivo de intervalo o destino, también cuando se bloquea el destino. Un guardado sin cambios no aumenta la revisión. |
| `target_revision` | Aumenta al seleccionar, quitar o invalidar el destino. Conserva su valor ante cambios exclusivos de intervalo. |

El intervalo y el destino se guardan mediante operaciones que actualizan solo sus campos y revisiones. El último commit correcto de intervalo es el valor vigente. Los cambios previos del esquema de usuarios y la integración se conservan.

El guardado comprueba que la versión de Cloudflare consultada sigue vigente. La sustitución de la integración que excluya la zona del destino bloquea ese destino en la misma transacción. Un registro confirmado como inexistente o que ha dejado de ser A bloquea el destino si sus revisiones siguen vigentes. Una selección válida posterior, aunque tenga los mismos IDs, limpia el bloqueo y despierta el worker.

## Resultado de sincronización

Una única fila reemplazable para el último ciclo aplicable, separada del diagnóstico de incorporación del token. No contiene credenciales ni cuerpos de respuesta externos.

| Campo | Regla |
| --- | --- |
| `target_revision`, `cloudflare_version` | Identifican el destino y la integración del ciclo. Se descartan respuestas de otro destino o de una credencial sustituida. La revalidación de metadatos actualiza la versión del resultado en la misma transacción, ya que mantiene la credencial y su alcance. |
| `checked_at` | Fecha y hora UTC de fin de la comprobación. |
| `public_ip` | IPv4 pública validada durante el ciclo, o vacío si no pudo determinarse. |
| `status` | `unchanged`, `updated` o `error`. El estado `waiting` se deriva de la configuración y del último resultado aplicable. |
| `reason` | Código de causa controlado por IpSyncer. Distingue IP no disponible, destino perdido, acceso denegado, límite del proveedor, fallo temporal y escritura sin confirmación. |

Registrar un cambio como `updated` requiere una respuesta satisfactoria de Cloudflare que corresponda al registro y al contenido solicitado. Una lectura coincidente produce `unchanged` sin inferir permiso de escritura. El panel puede presentar la evidencia de una actualización cuando el último resultado aplicable es `updated`. El diagnóstico de Cloudflare sigue reflejando sus comprobaciones de incorporación.

## Transiciones

| Evento | Comportamiento |
| --- | --- |
| Arranque con destino válido | Leer configuración guardada y empezar una comprobación. |
| Sin destino, sin integración o destino bloqueado | Esperar sin iniciar escrituras DNS. Mantener el motivo visible. Una selección válida o una integración que complete la configuración puede habilitar el ciclo. |
| Ciclo finalizado con destino vigente | Conservar el resultado y armar un temporizador con el intervalo guardado. |
| Cambio de intervalo durante la espera | Descartar el temporizador e iniciar un ciclo con la última configuración confirmada. |
| Cambio de intervalo durante el ciclo | Conservar el ciclo en curso. Al terminar, iniciar el nuevo ciclo con el último intervalo confirmado. |
| Cambio o retirada del destino | Invalidar el resultado previo como estado del destino actual. Impedir una escritura que aún no comenzó, incluso si ya terminó la lectura previa del ciclo. |
| Cloudflare devuelve un error transitorio | Registrar el error si sigue siendo aplicable y programar el siguiente ciclo. El error no cambia la selección. |
