# Contratos HTTP

Todas las rutas requieren sesión. HTML redirige al login sin sesión; JSON devuelve 401 con formato existente `{"error":{"code":"unauthorized","message":"..."}}`. Cache-Control: no-store. Todos los POST requieren origen autorizado y application/json, límite 4096 bytes salvo configure: decodificación incremental sin máximo fijo de bytes ni zonas, validación por elemento y deadline y rechazo de campos desconocidos. Nunca devolver token, ciphertext, nonce ni respuesta cruda de Cloudflare.

| Método y ruta | Entrada | Salida |
| --- | --- | --- |
| GET /settings/cloudflare | — | HTML de configuración, sin secreto |
| GET /api/cloudflare | — | JSON configured, version, token_kind, account_id, zones, validation; sin secreto |
| POST /api/cloudflare/zones | token, token_kind, account_id opcional | JSON zones [{id,name}], partial y checks de credencial/acceso |
| POST /api/cloudflare/configure | token, token_kind, account_id opcional, zone_ids, expected_version (0 si no existe) | JSON saved, validation; revalida siempre antes de guardar |
| POST /api/cloudflare/revalidate | expected_version | JSON validation de configuración guardada |

Token no vacío ni solo espacios, máximo 1024 bytes, sin caracteres de control; no registrar valor rechazado. IDs de zona/cuenta: 32 caracteres hexadecimales. zone_ids: uno o más distintos. Antes de guardar verificar pertenencia a zonas accesibles. Account ID no es una URL.

Los diagnósticos completos o parciales conocidos usan 200 incluso si saved=false: validation contiene scope, checked_at, status, partial y checks según data-model.md. Un rechazo del proveedor identifica denegación de acceso, sin afirmar un permiso concreto no demostrado. Si falla descubrimiento temporalmente, devolver partial=true y explicación recuperable, sin interpretar lista vacía como ausencia de zonas.

Errores de solicitud: 400 invalid_request; origen: 403 invalid_origin; versión obsoleta: 409 conflict; sin configuración para revalidar: 409 not_configured; clave ausente o datos no descifrables: 503 configuration_unavailable; error interno de persistencia: 503 unavailable. Mantener el formato error/code/message existente. No devolver mensajes del proveedor directamente.

Límite total del handler: 30 segundos; consultas externas con contexto de 25 segundos y cancelación al desconectar. Sin reintentos automáticos; 429 indica reintento posterior. No hay cookies ni llamadas del navegador a Cloudflare.

## Consultas externas permitidas

Base fija HTTPS api.cloudflare.com/client/v4; sin redirecciones y sin destino configurable por usuario.

- GET /user/tokens/verify para user.
- GET /accounts/{account_id}/tokens/verify para account.
- GET /zones, paginado, para zonas accesibles.
- GET /zones/{zone_id}/dns_records con per_page=1 para comprobar lectura, descartando contenido.

No llamar Token Details ni métodos de escritura. DNS Edit genera resultado unverifiable con mensaje: «No se puede comprobar el permiso Zone / DNS / Edit sin permisos adicionales o modificar DNS. Revisa este permiso en Cloudflare; la configuración se puede guardar con advertencia si las demás comprobaciones son satisfactorias».

Guardado: Permitir guardar con advertencia persistente únicamente cuando credencial, lectura de zonas y lectura DNS estén verificadas para todas las zonas elegidas y solo DNS Edit siga no verificable. No declarar Preparado; denegaciones, otras incertidumbres y resultados parciales bloquean el guardado. El resultado saved_with_warning mantiene checks dns_edit=unverifiable y saved=true. No confundir persistencia con verificación completa.

Frontend: AbortController y temporizador de 30 segundos por petición, error recuperable, limpieza de progreso y descarte de respuestas tardías por ID de intento. Cancelar al cambiar candidato o navegar. Timeout de configure no confirma que no se guardó: recargar metadatos antes de reintentar, sin reenvío automático.

## Límites operativos implementados

Cada respuesta externa está limitada a 1 MiB. No hay máximo de páginas ni de zonas;
se aplica un presupuesto externo común de 25 segundos. JSON de configure se procesa
con tokens, strings codificadas de hasta 8192 bytes y números de hasta 64 caracteres
antes de materializarlos; token final máximo 1024 bytes, IDs validados por elemento,
versión Int64 no negativa. Objetos/arrays inesperados y campos duplicados se rechazan.
Una única comprobación externa puede estar en curso por proceso: las demás reciben
429 busy recuperable. Esto no limita la selección. Los demás POST mantienen 4096 bytes.
El contexto del handler es de 28 segundos, el plazo frontend 30 segundos y el transporte
HTTP del servidor admite escritura hasta 35 segundos. El ReadTimeout existente de
10 segundos acota la recepción lenta, sin máximo funcional de zonas.
