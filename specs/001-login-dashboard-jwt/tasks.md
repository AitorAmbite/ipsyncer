# Tasks: Login JWT y dashboard DDNS

**Input**: spec.md, plan.md, research.md, data-model.md, contracts/http.md y quickstart.md de esta carpeta.
**Tests**: Incluidos para los escenarios verificables de la spec y la estrategia del plan. Las tareas son trabajo pendiente, no pruebas superadas.
**Formato**: [P] identifica archivos independientes que pueden trabajarse en paralelo una vez satisfechas sus dependencias; US1–US3 corresponden a las historias de la spec. Rutas relativas a la raíz del repositorio.

## Phase 1: Setup

Inicializar herramientas y recursos; sin implementar historias todavía.

- [X] T001 Inicializar módulo Go y fijar versiones compatibles de Go, Gin, JWT v5, x/crypto y modernc SQLite en `go.mod`, `go.sum`; crear entrada `cmd/ipsyncer/main.go`.
- [X] T002 [P] Configurar Tailwind v4 CLI con versiones bloqueadas, scripts build:css y entrada CSS en `package.json`, `package-lock.json`, `web/styles/input.css`.
- [X] T003 [P] Excluir secretos, archivos SQLite, dependencias y binarios en `.gitignore` y `.dockerignore`; añadir configuración sin credenciales reales en `.env.example`.

## Phase 2: Foundational

Bloquea las historias: configuración, almacenamiento y seguridad HTTP compartida.

- [X] T004 Implementar configuración validada en `internal/config/config.go`: origen público exacto, clave JWT aleatoria mínima de 32 bytes, ruta SQLite, dirección y cookie Secure obligatoria en producción; excepción HTTP local explícita.
- [X] T005 [P] Implementar apertura y migración transaccional SQLite en `internal/store/sqlite.go` y `internal/store/migrations/001_users.sql`: `id` INTEGER PRIMARY KEY, `username` TEXT NOT NULL UNIQUE, `password_hash` TEXT NOT NULL, `created_at` TEXT NOT NULL (UTC); sin tablas DNS.
- [X] T006 [P] Preparar recursos embed y layout común en `web/embed.go` y `web/templates/layout.html`, sirviendo CSS/JS locales desde el binario sin dependencia del directorio actual.
- [X] T007 Implementar middleware compartido y errores en `internal/web/middleware.go`: no-store para login y contenido privado, JSON de error uniforme, protección Origin/Referer en POST, application/json, límite 4 KiB y logs sin credenciales; proxies no confiables por defecto.
- [X] T008 Conectar servidor Gin, configuración, migración y apagado/cierre de base en `cmd/ipsyncer/main.go` y `internal/web/router.go`; todavía no servir contenido privado sin middleware de autenticación.

## Phase 3: US1 — Acceder con credenciales reales (P1)

Objetivo: login y bootstrap reales. Prueba independiente: crear cuenta, autenticar y verificar cookie; el destino dashboard se integra en US2.

- [X] T009 [US1] Definir casos de bootstrap en `internal/store/bootstrap_test.go`: base nueva, contraseña ausente, reinicio con secreto distinto/ausente y creación concurrente; comprobar un único admin y hash/datos originales conservados. Ejecutarlos en rojo antes de implementar el bootstrap.
- [X] T010 [P] [US1] Definir contratos de login en `internal/web/login_test.go`: éxito, vacíos, usuario inexistente/clave incorrecta con mismo 401, JSON inválido/campos desconocidos, 400/403/429/503 y atributos de cookie; comprobar errores sin secretos.
- [X] T011 [US1] Implementar acceso User y bootstrap en `internal/store/users.go` y `internal/store/bootstrap.go`: usuario exacto admin, hash bcrypt coste 12, consulta antes de exigir secreto, inserción transaccional sin actualizar ante conflicto, confirmar existencia; fallo sin cuenta válida impide servir.
- [X] T012 [US1] Implementar validación de credenciales en `internal/auth/password.go`: usuario 1–128 caracteres, contraseña 1–72 bytes sin recortar/truncar, comparación bcrypt y hash auxiliar para usuario inexistente; medir coste 12.
- [X] T013 [US1] Implementar emisión/verificación JWT y cookie en `internal/auth/session.go`: HS256 exclusivamente, sub válido, iss ipsyncer, aud ipsyncer-web, iat y exp obligatorio a 60 minutos, reloj controlable; cookie ipsyncer_session HttpOnly, SameSite Strict, Path=/, sin Domain ni persistencia prolongada ni token en JSON/localStorage.
- [X] T014 [US1] Implementar límite por peer de cinco fallos/15 minutos, 429 y Retry-After en `internal/auth/limiter.go`; expirar entradas en memoria y no confiar en IP reenviada por proxies no configurados.
- [X] T015 [US1] Implementar GET /login y POST /api/login en `internal/web/login.go`, conforme a `contracts/http.md`, con errores genéricos, 503 ante indisponibilidad y redirección fija al dashboard.
- [X] T016 [P] [US1] Crear tarjeta login adaptable del adjunto en `web/templates/login.html` y `web/static/login.js`: usuario, contraseña, Mostrar/Ocultar, envío real JSON, prevención de doble envío, errores accesibles, conservar solo usuario ante fallo; sin registro, recordar sesión ni recuperación.
- [X] T017 [US1] Después de completar T015 y T016, invocar bootstrap antes de escuchar HTTP en `cmd/ipsyncer/main.go` y verificar pruebas US1 en `internal/store/bootstrap_test.go` y `internal/web/login_test.go`; registrar resultado sin secretos en `specs/001-login-dashboard-jwt/validation.md`.

- [X] T026 [US1] Después de T013 y T015, centralizar guardia de páginas/API en `internal/auth/middleware.go` y conectarla en `internal/web/router.go`: HTML 303 al login, API 401 JSON, fallo de almacenamiento distinguido de credenciales inválidas; reutilizarla en dashboard y redirigir GET / y /login según sesión.

## Phase 4: US2 — Dashboard sin datos inventados (P1)

Objetivo: panel vacío honesto y preparado para proyecciones reales. Prueba independiente: sesión de prueba válida, respuesta vacía, fallo de lectura y filtros sobre fixtures solo de tests.

- [X] T018 [US2] Definir contratos de resumen en `internal/web/dashboard_test.go`: records [] nunca null, IP/chequeo null, conteos de colección vacía 0, sincronizados/pendientes null; probar error 503 y HTML/JSON separados antes de implementar.
- [X] T019 [US2] Definir proyección y lectura en `internal/web/dashboard_data.go`: public_ip string|null, last_check_at UTC|null, watched_count/watchable_count enteros no negativos y synced_count/pending_count entero|null; lista vacía real sin semillas ni integración externa, métricas globales independientes de filtros.
- [X] T020 [US2] Implementar GET /dashboard y GET /api/dashboard en `internal/web/dashboard.go`; depende de T026, adelantada al cierre de US1; reutilizar su guardia común, que verifica sesión y existencia del usuario, antes de devolver datos; sin cookie válida jamás renderizar contenido privado.
- [X] T021 [P] [US2] Crear sidebar, encabezado, cuatro tarjetas y tabla Vigilar/Nombre/Tipo/Contenido/Proxy/TTL/Estado en `web/templates/dashboard.html`, con paleta y jerarquía del adjunto y marca IpSyncer; sin navegación a páginas inexistentes ni afirmaciones de chequeo/cifrado no implementadas.
- [X] T022 [US2] Implementar carga, vacío, error recuperable, Sin datos y búsqueda/filtro por zona en `web/static/dashboard.js`: usar textContent, distinguir ningún registro de ninguna coincidencia, reaccionar a 401 y no cambiar métricas globales al filtrar; sin mocks en producción.
- [X] T023 [US2] Deshabilitar con explicación los controles sin backend real u omitirlos en `web/templates/dashboard.html` y `web/static/dashboard.js`; eliminar simulación de IP, vigilancia operativa y mensajes falsos de sincronización.
- [X] T024 [US2] Verificar exclusivamente contratos HTTP, resumen vacío y error de lectura mediante dependencias de prueba en `internal/web/dashboard_test.go`, sin rutas de fallo productivas; la búsqueda, los filtros y mensajes del JavaScript real se comprueban por separado en T036. Documentar resultado en `specs/001-login-dashboard-jwt/validation.md`.

## Phase 5: US3 — Proteger y cerrar sesión (P1)

Objetivo: ciclo completo de sesión. Prueba independiente: JWT válido, ausente, alterado y expirado, logout y recarga.

- [X] T025 [US3] Definir casos de seguridad en `internal/auth/session_test.go` y `internal/web/session_test.go`: algoritmo erróneo, firma alterada, exp ausente/expirado, emisor/audiencia/sujeto inválidos, usuario inexistente y logout con/sin sesión; reloj controlado sin esperas.
- [X] T027 [US3] Implementar POST /api/logout en `internal/web/logout.go`: origen y JSON {} válidos, 204 incluso sin sesión, cookie eliminada con atributos coincidentes y Max-Age negativo; sin prometer revocación del JWT copiado.
- [X] T028 [US3] Añadir cierre de sesión y aviso de caducidad en `web/templates/dashboard.html`, `web/static/dashboard.js` y `web/templates/login.html`; impedir mostrar datos de una carga anterior tras fallo de autenticación y revalidar al volver mediante historial.
- [X] T029 [US3] Verificar protección de todas las rutas, no-store, cookie y flujo entrar/salir/volver atrás en `internal/web/session_test.go`; documentar comprobación de navegador en `specs/001-login-dashboard-jwt/validation.md`.

## Phase 6: Acabado y validación transversal

Cerrar distribución, documentación y criterios de aceptación; ninguna publicación implícita.

- [X] T030 Crear construcción Docker en etapas CSS/Go/runtime en `Dockerfile` y servicio en `compose.yaml`, fijando imágenes, runtime sin root, /data escribible y volumen SQLite persistente; no incorporar secretos en capas.
- [X] T031 [P] Documentar instalación, secretos externos, creación idempotente de admin, HTTP local/HTTPS, límites JWT y persistencia en `README.md`, `.env.example` y `specs/001-login-dashboard-jwt/quickstart.md`; no incluir credenciales por defecto.
- [X] T032 Verificar teclado, foco, etiquetas, errores anunciables y diseño 360/1440 px; corregir `web/styles/input.css`, `web/templates/login.html` y `web/templates/dashboard.html` y registrar resultado real en `specs/001-login-dashboard-jwt/validation.md`.
- [X] T033 Ejecutar gofmt, go vet ./..., go test ./..., go test -race ./..., compilación CSS y escenarios Docker/reinicio con volumen de `specs/001-login-dashboard-jwt/quickstart.md`; registrar resultados y límites en `specs/001-login-dashboard-jwt/validation.md`, sin declarar checks no ejecutados.

- [X] T034 Implementar puerta reproducible de cobertura global de sentencias Go >=80 % en `scripts/check-coverage.sh`: instrumentar todos los paquetes de aplicación con -coverpkg, incluidos cmd/ipsyncer e internal/ sin tests directos, generar coverage.out, calcular total ponderado sin redondear y devolver error por debajo del umbral; excluir solo dependencias, recursos y archivos generados.
- [X] T035 Completar pruebas de comportamiento y errores relevantes en `cmd/ipsyncer/main_test.go`, `internal/config/config_test.go`, `internal/store/*_test.go`, `internal/auth/*_test.go` e `internal/web/*_test.go` según los huecos del informe; ejecutar `scripts/check-coverage.sh` después de T034 y registrar porcentaje, comando y resultado en `specs/001-login-dashboard-jwt/validation.md`; no sustituir escenarios de interfaz ni añadir assertions triviales para subir cobertura.

- [X] T036 Verificar en navegador el JavaScript real de `web/static/dashboard.js`: búsqueda, filtro por zona, ausencia de coincidencias, vacío inicial y error recuperable; usar datos aislados solo durante pruebas, nunca una ruta demo productiva. Registrar procedimiento y resultados diferenciados de las pruebas HTTP en `specs/001-login-dashboard-jwt/validation.md`; ejecutar después de T022/T024 y antes de cerrar T033.

## Dependencias y orden

Setup → Foundational → US1 → US2 → US3 → acabado. Todas las historias son P1; el orden resuelve las dependencias reales de sesión e interfaz. T026 se ejecuta al cierre de US1, después de T013/T015 y antes de T020; su identificador se conserva para trazabilidad. No exponer el dashboard antes de disponer de guardia de autenticación. US2 se prueba con sesión válida aislada; US3 reutiliza la sesión US1 y completa las rutas de US2. Dentro de cada fase, modelos/servicios preceden a handlers y a integración; las pruebas se definen antes del comportamiento y se comprueba su fallo cuando ya exista infraestructura compilable.

Ejemplos de paralelismo: T002/T003 tras T001; T005/T006 tras T004; en US1 T010 junto a T009 y T016 junto a T014 tras fijar los contratos; T017 siempre después de T015 y T016; en US2 T021/T022 tras T020; en US3 los archivos de pruebas T025 pueden repartirse sin editar el mismo archivo. T031 puede avanzar junto a T030 después de las historias. No implica lanzar agentes automáticamente.

## Estrategia de entrega

Primer incremento: setup, fundamentos y US1 con bootstrap/login verificables. El MVP utilizable solicitado requiere además US2 y US3: dashboard protegido y cierre de sesión. Completar las tres historias y la validación antes de dar la funcionalidad por terminada. Los fixtures solo se permiten en pruebas aisladas y nunca alimentarán el producto.

Siguiente fase: ejecutar speckit-analyze sobre spec, plan y estas tareas antes de implementar. Después de implementar, usar converge para detectar trabajo restante. No crear commits, PR, publicar ni desplegar sin autorización; una futura PR exige las revisiones de código y seguridad del repositorio.
