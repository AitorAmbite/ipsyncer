# Validación de Login JWT y dashboard DDNS

| Comportamiento | Evidencia |
| --- | --- |
| FR-001–004 y FR-014. Login y panel en español, formulario accesible, Mostrar/Ocultar, teclado y anchos de 360 y 1440 px | `scripts/check-browser.cjs` pasó en Chromium. También comprobó que el indicador permanece visible con una respuesta inicial demorada, que se carga el CSS compilado y que el ancho de la tabla no desborda la página. |
| FR-005–007, FR-013 y SC-003/005. Panel vacío real, métricas desconocidas, errores y filtros | `TestDashboardEmptyAndUnavailable` verificó HTML y JSON, cero registros y 503 distinguible. Chromium comprobó el estado vacío real y luego búsqueda, zona, sin coincidencias, reintento y métricas globales usando respuestas interceptadas solo en la prueba. |
| FR-008. Alta de admin con credenciales reales, idempotencia y ausencia de contraseña predeterminada | `TestBootstrapAdmin`, `TestStoreRejectsUnavailableDatabase`, `TestRunRequiresBootstrapBeforeOpeningHTTP` y `TestCredentialsDoNotTruncate`. Verificado un único registro tras bootstrap concurrente y acceso con la contraseña original al recrear un contenedor sobre el volumen existente. |
| FR-009 y FR-011, SC-001/002. JWT firmado, verificación, caducidad y logout | `TestSessionClaimsAndExpiration`, `TestSessionRejectsInvalidTokens`, `TestProtectedRoutesAndLogout` y `TestSessionRequiresExistingAccount`. Chromium verificó el flujo de entrar, salir, volver atrás y solicitar de nuevo la ruta privada. |
| FR-010/012. Cookie segura, CSRF, límites, caché y errores genéricos | `TestPostRequiresTrustedOriginAndJSON`, `TestLoginValidationAndRateLimit`, `TestTrustedProxyKeepsIndependentLoginLimits`, `TestTrustedProxyMustBeAnExactIP`, `TestConfiguredOriginMatchesBrowserSerialization` y `TestLimiterConcurrencyAndWindow`. Se verificó que el cliente directo no puede cambiar su límite mediante una cabecera y que dos clientes de un proxy confiable tienen límites separados. |
| FR-015. Compilación, Docker y persistencia | `npm run build:css`, `docker build` y `docker compose config --quiet` pasaron. Dos contenedores temporales con un volumen nuevo verificaron la cuenta, el CSS embebido y el JSON vacío. Ambos se ejecutaron con UID/GID 65532. |
| FR-016 y SC-006. Umbral del 80 % | `sh scripts/check-coverage.sh` pasó y generó `coverage.out`. Cobertura global **86,89 %** (265 de 305 sentencias), ponderada por sentencias y con bloques instrumentados repetidos contabilizados una vez. |

## Cobertura por paquete

| Paquete | Sentencias cubiertas | Cobertura |
| --- | ---: | ---: |
| `cmd/ipsyncer` | 11/33 | 33,33 % |
| `internal/auth` | 58/59 | 98,31 % |
| `internal/config` | 52/52 | 100,00 % |
| `internal/store` | 34/44 | 77,27 % |
| `internal/web` | 110/117 | 94,02 % |
| **Global** | **265/305** | **86,89 %** |

`web` solo declara recursos embebidos y no tiene sentencias ejecutables. La ejecución aislada de `TestCredentialsDoNotTruncate`, que incluye un hash bcrypt de coste 12 y su comparación, tardó 0,36 s en este entorno. Es una medición local.

La revisión estática independiente detectó el límite compartido detrás del proxy y que el ejemplo HTTP local escuchaba en todas las interfaces. Se corrigieron con una IP de proxy explícita y enlace local a loopback. `govulncheck ./...` terminó con cero vulnerabilidades alcanzables. Registró tres avisos en módulos requeridos cuyos símbolos afectados no detectó en uso. El escaneo cubre el código Go y sus dependencias. Chromium y Docker se probaron en loopback. Los atributos de cookie para HTTPS se comprobaron en pruebas HTTP automatizadas.

También pasaron `go vet ./...`, `go test -race ./...`, las comprobaciones sintácticas de JavaScript y shell, y `git diff --check`.
