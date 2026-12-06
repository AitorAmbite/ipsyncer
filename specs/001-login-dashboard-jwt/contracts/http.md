# Contratos HTTP

Todas las rutas comparten origen. Las páginas renderizadas usan text/html. La API usa application/json en las respuestas con cuerpo. Datos privados y login llevan Cache-Control: no-store. Errores JSON: `{"error":{"code":"...","message":"..."}}`, sin secretos ni detalles internos.

| Método y ruta | Entrada | Resultado |
| --- | --- | --- |
| GET / | Ninguna | 303 a /dashboard con sesión válida o /login sin ella |
| GET /login | Ninguna | 200 HTML; 303 a dashboard si autenticado |
| GET /dashboard | Cookie | 200 HTML protegido; 303 a /login?reason=session si no válido; 503 sin cuerpo si falla la lectura de la sesión en SQLite |
| POST /api/login | JSON username y password | 200 {"redirect":"/dashboard"} y cookie; 400 entrada inválida, 401 credenciales inválidas, 403 origen inválido, 429 límite, 503 base no disponible |
| POST /api/logout | Cookie y JSON {} | 204 y eliminación cookie, incluso sin sesión; 400 si el cuerpo o tipo de contenido es inválido; 403 origen inválido |
| GET /api/dashboard | Cookie | 200 resumen; 401 sesión inválida; 503 lectura fallida |

Login no acepta redirecciones arbitrarias. Límite de cuerpo 4 KiB; usuario 1–128 caracteres, contraseña 1–72 bytes; no recortar ni transformar contraseña. Rechazar JSON inválido o campos desconocidos. Logout también exige tipo JSON y origen válido.

Cookie `ipsyncer_session`, HttpOnly, Path=/, SameSite=Strict, Secure en producción, sin Domain; sin Max-Age persistente al crear. Caducidad efectiva en JWT. Logout usa Max-Age negativo. No emitir JWT en cuerpo de respuesta. Los errores no distinguen usuario inexistente de contraseña incorrecta.

Respuesta inicial GET /api/dashboard:

```json
{"public_ip":null,"last_check_at":null,"watched_count":0,"watchable_count":0,"synced_count":null,"pending_count":null,"records":[]}
```

La vista representa null como «Sin datos». No hay endpoint de simulación, sincronización, creación de registros ni gestión de tokens. JS muestra carga, vacío, error y filtros sin coincidencias como estados diferentes, y ante 401 navega al login. Interpolación de contenido con html/template o textContent, nunca HTML sin escapar. Los filtros se aplican localmente, sin cambiar métricas globales.
