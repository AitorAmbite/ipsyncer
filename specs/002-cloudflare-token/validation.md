# Validación de Cloudflare

## Resultado

Implementados los 12 requisitos funcionales y los 5 criterios mediante cliente de
consultas, persistencia cifrada, handlers protegidos y formulario HTML/JS.
Las comprobaciones de esta fase no utilizaron credenciales reales ni modificaron DNS.
DNS Edit permanece no verificable y se permite guardar con advertencia cuando las
lecturas y credencial están verificadas; nunca se presenta ese estado como Preparado.

## Evidencia

| Requisito | Evidencia ejecutada |
| --- | --- |
| FR-001, autenticación y formatos | TestCloudflareProtectedRoutes, suite de sesión/origen existente |
| FR-002, selección sin máximo y guardado | TestValidateUnlimitedZonesAndAccount; TestCloudflareSaveRevalidateAndPreserve con 40 zonas y cuerpo superior a 4096 bytes por router real; CloudflareBrowser con 30 zonas |
| FR-003/004/005/006/007/011, diagnóstico y cero mutaciones | TestValidateWarningAndFailures: warning, denied, temporary, invalid; transporte rechaza métodos distintos de GET; TestCancelledDiscoveryIsPartial |
| FR-008, progreso y plazo frontend | scripts/check-cloudflare-browser.cjs: timeout con reloj virtual, mensaje recuperable y progreso limpio |
| FR-009, secreto y cifrado | TestCloudflareEncryptionAndConflict; TestCloudflareKeyConfiguration; browser comprueba campo vacío y handler ausencia de token en respuesta |
| FR-010, preservación y revalidación | TestCloudflareSaveRevalidateAndPreserve; TestCloudflareEncryptionAndConflict |
| FR-012, regresiones | scripts/check-browser.cjs: login, teclado, estados, filtros, tamaños y logout |
| SC-001/002/003 | Matriz de resultados del cliente y advertencia visible en navegador |
| SC-004 | Deadline externo común y timeout de navegador probado sin espera real |
| SC-005 | Transporte GET exclusivo, prueba de cifrado y respuestas sin secreto |
| Protección de entradas sin máximo de zonas | TestCloudflareDecodeRejectsOversizeEarly: token y número excesivos, estructura inesperada, campos duplicados e IDs inválidos |

## Comandos y resultados

- `GOCACHE=/tmp/ipsyncer-go-cache go test ./...`: correcto.
- `GOCACHE=/tmp/ipsyncer-go-cache go vet ./...`: correcto.
- `npm run build:css`: correcto, Tailwind 4.3.3.
- `node --check web/static/cloudflare.js`: correcto.
- `GOCACHE=/tmp/ipsyncer-go-cache sh scripts/check-coverage.sh`: cobertura global 80.34 %, mínimo 80 %, salida 0 (antes de añadir TestCloudflareKeyConfiguration, que también pasó por separado).
- Chromium con scripts/check-cloudflare-browser.cjs: correcto, respuestas simuladas en navegador.
- Chromium con scripts/check-browser.cjs contra binario temporal real: correcto.

Playwright y Chromium se utilizaron desde /tmp; no se añadieron dependencias al proyecto.
Se necesitaron permisos para caché/puerto/navegador del entorno; no se modificaron secretos.

## Seguridad y límites

Revisión independiente por agente security_cf del código local: hallazgo de asignación
no acotada al decodificar cerrado tras pasar a Token/UseNumber, límites por escalar y
control de concurrencia. También se corrigió y verificó el límite accidental de configure.
Relectura final: sin fallos detectados en el alcance. No es revisión de CVEs ni puerta de PR.
No se ha hecho revisión de código independiente ni se ha creado commit o PR.

No se comprobó Cloudflare real; las pruebas del proveedor usan transporte simulado.
La validación de interfaz fue automatizada en Chromium y no una evaluación humana con
lector de pantalla. No hay garantía de verificar DNS Edit ni vigilancia automática.

## Ampliación de cobertura

Cobertura global final: **89.89 % (640/712 sentencias)**. Ejecutado
`GOCACHE=/tmp/ipsyncer-go-cache sh scripts/check-coverage.sh`, salida 0.
Solo se añadieron pruebas; no se modificó código de producción.

| Comportamiento | Prueba nueva |
| --- | --- |
| Consulta pública sin secreto y rechazo de cifrado corrupto | TestCloudflareStoredMetadataAndProtection |
| Entradas inválidas y configuración ausente | TestCloudflareInvalidRequestsAndMissingConfiguration |
| Error de base de datos sanitizado | TestCloudflareDatabaseFailureIsSanitized |
| Exclusión concurrente y liberación tras fallo | TestCloudflareBusyAndReleaseAfterFailure |
| Escritura fallida conserva token, versión y estado | TestCloudflarePersistenceFailurePreservesConfiguration |
| Paginación completa/parcial, duplicados e IDs inválidos | TestDiscoveryPaginationAndPartialResults |
| Respuesta malformada, fallida o superior a 1 MiB | TestProviderMalformedAndOversizedResponses |
| Redirección externa no recibe token | TestProviderRedirectIsNotFollowed |
| Zona fuera del alcance no permite guardado | TestSelectedZoneOutsideScopeCannotBeSaved |

Cobertura por función: cfData 100 %, cfPost 91.7 %, cfRevalidate 97.3 %,
Discover 95.8 %. Son métricas de sentencias, no cobertura de ramas ni de JavaScript.

Detector de carreras: `GOCACHE=/tmp/ipsyncer-go-cache go test -race ./internal/web ./internal/cloudflare`
terminó con salida 0, incluyendo el caso concurrente. Esta ejecución se inició antes
de añadir TestCloudflarePersistenceFailurePreservesConfiguration; ese último caso
pasó en la ejecución normal completa de cobertura.
