# Modelo de datos

## User (persistente)

Tabla `users`: `id` INTEGER PRIMARY KEY, `username` TEXT NOT NULL UNIQUE, `password_hash` TEXT NOT NULL, `created_at` TEXT NOT NULL (UTC). No guardar contraseña original. El bootstrap usa exactamente `admin`; no se normalizan usuarios de forma que cree identidades ambiguas. Sin edición o borrado por HTTP.

Arranque: abrir base → aplicar migración transaccional → buscar admin → conservar si existe; si no existe validar secreto inicial y crear hash → insertar sin actualizar ante conflicto → confirmar existencia. Un fallo sin cuenta válida impide servir la aplicación. La contraseña inicial no es obligatoria tras crear admin.

## JWT (no persistente)

`sub`: id del usuario; `iss`: ipsyncer; `aud`: ipsyncer-web; `iat`: emisión UTC; `exp`: emisión + 60 minutos. Firma HS256 con clave externa validada. Estado: ausente → válido → caducado; logout elimina cookie. No hay tabla de sesiones ni refresh tokens.

## Dashboard (proyección)

`public_ip`: string|null; `last_check_at`: fecha UTC|null; `watched_count`, `watchable_count`: enteros no negativos; `synced_count`, `pending_count`: entero|null cuando no pueda determinarse sin IP; `records`: lista. Actual: IP/chequeo null, conteos de colección vacía 0, sincronizados/pendientes null y records []. No se persiste esta proyección.

Registro futuro: id, zone, name, type, content, proxied, ttl, watched y status; valores desconocidos null. Estados solo a partir de evidencia real. No implica implementar proveedor en esta fase. Filtros y métricas globales no modifican datos; métricas globales se calculan antes de filtrar.
