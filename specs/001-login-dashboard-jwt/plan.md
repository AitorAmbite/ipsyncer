# Implementation Plan: Login JWT y dashboard DDNS

**Branch**: `t3/spec-ddns-panels-jwt-login` | **Date**: 2026-12-06 | **Spec**: [spec.md](spec.md)
**Input**: `specs/001-login-dashboard-jwt/spec.md`

## Summary

Crear una aplicación Go con dos vistas HTML de servidor: login real con JWT en cookie y dashboard protegido. SQLite conserva cuentas; el arranque crea `admin` solo si falta. El dashboard entrega listas vacías y valores desconocidos mientras no exista una fuente real. No se implementan integración Cloudflare ni sincronización.

## Technical Context

**Language/Version**: Go; fijar versión estable soportada exacta en go.mod y Dockerfile al implementar.
**Primary Dependencies**: Gin, golang-jwt/jwt/v5, golang.org/x/crypto/bcrypt, modernc.org/sqlite; html/template y database/sql estándar. Tailwind CSS v4 y su CLI solo para construir CSS. Versiones exactas bloqueadas en go.sum y package-lock.json al implementar.
**Storage**: SQLite mediante driver sin CGO, una tabla users y migración inicial transaccional. Sin ORM.
**Testing**: Cobertura global mínima obligatoria del 80 % de sentencias Go, incluyendo paquetes sin tests directos mediante -coverpkg; informe reproducible y comprobación automática del umbral sin redondear al alza. testing, httptest y base temporal aislada; pruebas de concurrencia del bootstrap y contratos HTML/JSON.
**Target Platform**: Linux en Docker; TLS terminado por proxy de confianza en producción.
**Project Type**: Aplicación web monolítica con HTML y API JSON del mismo origen.
**Performance Goals**: Login y renderizado local completan su flujo sin servicios externos; evitar trabajo de hash en cada petición autenticada. No se añaden objetivos de carga no solicitados.
**Constraints**: Sin SPA, mocks ni secretos incorporados; volumen SQLite; accesibilidad a 360/1440 px; sesión de 60 minutos.
**Scale/Scope**: Un administrador inicial, dos páginas y tres endpoints JSON; una instancia de aplicación en este alcance.

## Constitution Check

Puerta anterior al diseño: aprobada. Go/Gin, SQLite, HTML del servidor, JSON, Docker y Tailwind v4 coinciden con la constitución. KISS: un binario, una base, sin ORM, refresh tokens, servicios adicionales ni integración externa. DRY: un middleware de autenticación, un servicio de credenciales y un modelo compartido de resumen. Pruebas distinguen HTML de JSON. No se publica ni crea commit.

Puerta posterior al diseño: aprobada con los mismos criterios. Los contratos documentan límites de logout, CSRF y creación idempotente de admin. Las revisiones de código y seguridad siguen siendo obligatorias antes de una futura PR; este plan no las sustituye.

## Project Structure

### Documentation (this feature)

`spec.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/http.md`, `quickstart.md`; `tasks.md` se generará en la siguiente fase.

### Source Code (repository root)

```text
cmd/ipsyncer/main.go
internal/config/
internal/store/           # SQLite, migración y bootstrap
internal/auth/            # hash, JWT, cookies y middleware
internal/web/             # rutas, formularios, JSON y resumen
web/templates/           # layout, login y dashboard
web/static/              # CSS compilado y JS pequeño local
web/styles/input.css
Dockerfile
compose.yaml
go.mod
go.sum
package.json
package-lock.json
```

Pruebas Go junto a sus paquetes. Plantillas y recursos integrados en el binario mediante embed desde un paquete web apropiado, sin depender del directorio de ejecución.

**Structure Decision**: Un proyecto Go con paquetes pequeños por responsabilidad; sin capas genéricas de repositorio ni frontend independiente.

## Diseño y secuencia

1. Inicializar módulos, compilación CSS v4 reproducible, configuración validada, SQLite y migración de users.
2. Crear admin mediante transacción e índice único. Consultar existencia antes de exigir contraseña inicial; si existe, ignorar esa configuración. Si falta, exigir secreto, generar hash e insertar con conflicto controlado. La concurrencia nunca actualiza una cuenta existente.
3. Implementar autenticación, JWT HS256 con clave aleatoria de al menos 32 bytes, claims sub/iss/aud/iat/exp y algoritmo fijo. Validar que el usuario siga existiendo. Comparar hash ficticio cuando el usuario no existe para reducir diferencias de tiempo.
4. Implementar cookie de sesión de navegador HttpOnly, SameSite=Strict, Path=/, sin Domain ni persistencia prolongada; Secure obligatorio en producción. En desarrollo HTTP local permitir Secure=false solo mediante configuración explícita. Logout elimina la cookie con los mismos atributos.
5. Proteger POST por validación estricta de Origin contra origen público configurado; si falta Origin validar Referer, rechazar ambos ausentes. Solo JSON application/json en API, sin CORS. La limitación de login usa IP del peer y ventana en memoria: 5 fallos/15 minutos, 429 y Retry-After; no confiar en cabeceras proxy salvo proxies configurados. Limitar tamaño de cuerpos y longitud de credenciales; contraseña bcrypt de hasta 72 bytes sin truncamiento.
6. Crear vistas y estilos del adjunto; login progresivamente mejorado con fetch, dashboard con consulta JSON y búsqueda/filtro locales sobre datos reales. API actual devuelve colección vacía, métricas derivables 0 y desconocidas null. No crear tabla DNS ni datos semilla por adelantado. Sin controles operativos ficticios.
7. Verificar contratos, bootstrap, protección, caducidad, logout y estados vacíos/error; construir Docker en varias etapas, ejecutar sin root, volumen escribible en /data y documentar configuración/validación.

## Complexity Tracking

Sin violaciones de la constitución. El índice único y la transacción son necesarios para garantizar que admin no se duplique; no se introduce un sistema general de gestión de usuarios.

## Límites

JWT sin revocación global: logout elimina acceso del navegador, pero una copia robada sigue válida hasta expirar. Sin persistencia de rate limiting entre reinicios ni despliegue distribuido. Cuenta inicial sin rotación de contraseña por interfaz. Versiones exactas y pruebas ejecutables se fijan en implementación; este documento no afirma que exista código construido.

## Puerta de cobertura

Añadir scripts/check-coverage.sh: ejecutar la suite con instrumentación de todos los paquetes Go de aplicación, generar coverage.out, calcular la proporción global ponderada de sentencias cubiertas (no la media de porcentajes por paquete) y fallar si es menor que 0,80. Incluir cmd/ipsyncer e internal/; solo excluir dependencias, recursos y archivos generados, nunca lógica productiva. Conservar evidencia en validation.md. Cubrir comportamientos y errores relevantes, sin pruebas triviales destinadas únicamente a elevar la cifra.

## Ajustes de dependencias y validación

La guardia común de autenticación se construye al completar el login, antes de implementar el dashboard; este la reutiliza sin duplicar validaciones. La validación integrada del login espera tanto al handler como a la interfaz. Las pruebas Go HTTP verifican contratos y errores del servidor; la búsqueda, filtros y mensajes del JavaScript real se verifican por separado en navegador, con datos aislados de prueba cuando sean necesarios y sin habilitar datos demo en el producto.
