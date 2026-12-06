# Tasks: Token de Cloudflare y validación de permisos

**Input**: spec.md, plan.md, research.md, data-model.md y contracts/http.md de esta carpeta.
**Prerequisites**: Diseño documental existente. Ejecutar análisis de coherencia antes de implementar.
**Organization**: Historias US1 y US2 P1; US3 P2. [P] permite trabajo paralelo sobre archivos diferentes una vez satisfechas sus dependencias.
**Tests**: Validación proporcional exigida por criterios SC-001 a SC-005 y por el plan; no se han ejecutado pruebas de la funcionalidad.

## Límite del alcance

Permitir guardar con advertencia persistente únicamente cuando credencial, lectura de zonas y lectura DNS estén verificadas para todas las zonas elegidas y solo DNS Edit siga no verificable. No declarar Preparado; denegaciones, otras incertidumbres y resultados parciales bloquean el guardado.

## Phase 1: Setup

- [x] T001 Registrar la matriz FR-001 a FR-012 y SC-001 a SC-005 contra los escenarios de quickstart.md en specs/002-cloudflare-token/validation.md, incluyendo alta satisfactoria con advertencia y separando validaciones previstas de ejecutadas.
- [x] T002 Precisar en specs/002-cloudflare-token/contracts/http.md procesamiento incremental para configure sin máximo de zonas, límite de 1 MiB por respuesta externa y paginación sin máximo de páginas, acotada por deadline; agotamiento implica resultado parcial y no permite guardar.

## Phase 2: Foundational

Objetivo: tipos, persistencia protegida y transporte compartidos, sin cambiar login ni dashboard.

- [x] T003 Definir resultados y capacidades en internal/cloudflare/validation.go: scope «candidate o stored», config_version para stored, checked_at UTC, status «ready, saved_with_warning, incomplete, unverifiable o invalid», checks con capability «credential, zone_read, dns_read, dns_edit», zone_id opcional, status «verified, denied, unverifiable», code y mensaje local, y partial por resultado incompleto. Centralizar agregación invalid → incomplete → unverifiable → ready; ready exige al menos una zona y todas las capacidades verified.
- [x] T004 [P] Incorporar IPSYNCER_CLOUDFLARE_ENCRYPTION_KEY en internal/config/config.go: opcional, base64 de exactamente 32 bytes aleatorios, distinta de JWT; ausencia deshabilita Cloudflare y valor configurado inválido impide arranque sin revelar el valor.
- [x] T005 Crear protección AES-256-GCM en internal/store/cloudflare_crypto.go con nonce aleatorio por escritura, versión de formato y AAD ligada al singleton; errores sanitizados y sin sobrescribir datos indescifrables (depende de T004).
- [x] T006 Añadir tabla en internal/store/migrations/002_cloudflare.sql e integrar migración aditiva idempotente y transaccional en internal/store/sqlite.go: id «siempre 1», version «entero creciente», token_kind «user o account; account_id obligatorio solo para account», ciphertext/nonce/encryption_version «nunca serializado», zones_json «una o más, sin duplicados», last_checked_at «instante UTC nullable» y validation_json sin respuestas externas ni datos DNS.
- [x] T007 Implementar lectura de metadatos y escritura atómica en internal/store/cloudflare.go; separar DTO público de secreto cifrado, comprobar expected_version dentro de transacción y no mantener transacciones durante llamadas externas (depende de T003, T005 y T006).
- [x] T008 Crear cliente en internal/cloudflare/client.go usando net/http, base HTTPS fija, Bearer solo en cabecera, redirecciones prohibidas, contexto de 25 segundos, cancelación, límites de T002 y métodos externos exclusivamente GET; sin SDK, reintentos automáticos ni destinos configurables por navegador (depende de T002 y T003).

Checkpoint: infraestructura disponible; las siguientes fases pueden usar transporte inyectable y SQLite temporal para validación sin credenciales reales.

## Phase 3: US1 — Añadir y comprobar token (P1, MVP de alta con advertencia)

**Goal**: Descubrir zonas y obtener un diagnóstico honesto sin modificar DNS.
**Independent Test**: Token inválido no se activa; token con lectura correcta muestra edición no verificable y saved=true con advertencia persistente si solo DNS Edit no es verificable. El guardado con advertencia es un recorrido real, verificable con transporte simulado en pruebas.

- [x] T009 [US1] Implementar verify para user y account y listado paginado de zonas en internal/cloudflare/zones.go; account usa account ID explícito, sin autodetección por errores; conservar partial y distinguir cero zonas de listado interrumpido (depende de T008).
- [x] T010 [US1] Implementar evaluación de cada zona elegida en internal/cloudflare/validate.go: verificar pertenencia, consultar dns_records con per_page=1 y descartar contenido; DNS Edit siempre unverifiable en el cliente real, sin Token Details ni escrituras. No dar por verificadas capacidades dependientes de un paso fallido (depende de T009).
- [x] T011 [US1] Crear handlers de consulta, descubrimiento y configure en internal/web/cloudflare.go: token no vacío ni solo espacios, máximo 1024 bytes sin controles; IDs de cuenta/zona de 32 hexadecimales; zone_ids uno o más distintos; campos desconocidos rechazados. Decodificar configure incrementalmente sin límite fijo de bytes o zonas, conservando el límite de 4096 bytes en las otras rutas. Revalidar todo en servidor y guardar solo ready o saved_with_warning bajo la regla excepcional de DNS Edit con expected_version, 0 si no existe (depende de T007 y T010).
- [x] T012 [US1] Conectar GET /settings/cloudflare, GET /api/cloudflare y POST /api/cloudflare/zones y /api/cloudflare/configure en internal/web/router.go; reutilizar requireSession, jsonPost, noStore y apiError, servir cloudflare.js y conectar clave y cliente desde configuración. Devolver 503 configuration_unavailable si no hay clave; conservar arranque, login y dashboard (depende de T011).
- [x] T013 [US1] Crear web/templates/cloudflare.html con input password, tipo de token, account ID condicional, lista de zonas y ausencia de máximo de zonas, requisitos visibles, enlace desde web/templates/dashboard.html y resultados textuales aria-live; sin secretos incrustados (depende de T012).
- [x] T014 [US1] Crear web/static/cloudflare.js: descubrimiento y selección sin persistir candidato; limpiar campo tras envío, conservar secreto solo en memoria durante selección y eliminarlo tras resultado final, fallo o navegación. Usar AbortController y temporizador de 30 segundos por petición; abortar al cambiar candidato o navegar, mostrar error recuperable, limpiar progreso y descartar respuestas tardías mediante identificador de intento; tras timeout de guardado consultar metadatos antes de reintentar sin reenvío automático. Bloquear doble envío, invalidar resultados al cambiar candidato/zonas y escribir mensajes con textContent bajo CSP existente (depende de T013).
- [x] T015 [US1] Validar US1 y SC-003/SC-005 con casos en internal/cloudflare/client_test.go e internal/web/cloudflare_test.go: credencial inválida/caducada/revocada, rutas user/account, paginación y DNS Edit no verificable; rechazar cualquier método externo diferente de GET, comprobar HTML frente a JSON y ausencia de secretos en respuestas (depende de T014).

Checkpoint: MVP de alta con advertencia disponible; ningún token mínimo real se presenta como preparado.

## Phase 4: US2 — Entender y corregir permisos (P1)

**Goal**: Mostrar todas las carencias conocidas, incertidumbres y acciones correctivas.
**Independent Test**: Inyectar denegaciones, varias carencias y errores temporales; comprobar mensajes concretos sin inventar el permiso ausente.

- [x] T016 [US2] Añadir catálogo local de códigos y acciones en internal/cloudflare/messages.go: denegación ambigua no identifica permiso exacto; 429, 5xx, timeout y desconexión son temporales; fallo parcial conserva comprobaciones previas. Asociar nombres Zone / Zone / Read y Zone / DNS / Edit cuando exista evidencia o como requisito pendiente, sin afirmar ausencia no demostrada (depende de T010).
- [x] T017 [US2] Integrar catálogo y resultado parcial en internal/cloudflare/validate.go e internal/web/cloudflare.go; completar capacidades pendientes como unverifiable y limitar handler completo a 30 segundos, con margen para persistencia y respuesta (depende de T016).
- [x] T018 [US2] Ampliar web/templates/cloudflare.html y web/static/cloudflare.js con detalle por capacidad/zona, acción de corregir/reintentar, texto de edición no verificable definido en contracts/http.md, fecha y estado parcial; mostrar todas las carencias conocidas sin depender del color (depende de T017).
- [x] T019 [US2] Validar SC-001 a SC-004 en internal/cloudflare/validation_test.go e internal/web/cloudflare_diagnostics_test.go: lectura insuficiente, zona sin alcance, varias denegaciones, lectura sin edición demostrada, cero zonas, timeout y 429/5xx; no concluir falta de permiso por fallo temporal y conservar resultados parciales; verificar timeout frontend, cancelación y descarte de respuestas tardías (depende de T018).

Checkpoint: diagnóstico completo y accionable, sin cambios externos.

## Phase 5: US3 — Revalidar y sustituir (P2)

**Goal**: Consultar estado guardado y preservar configuración anterior ante candidatos fallidos o concurrencia.
**Independent Test**: Usar fixture cifrada de configuración y transporte de pruebas para revalidar y sustituir; las fixtures no se incorporan a ejecución normal.

- [x] T020 [US3] Implementar revalidación en internal/web/cloudflare_revalidate.go y ruta POST /api/cloudflare/revalidate en internal/web/router.go: expected_version requerido, descifrado solo servidor, 409 not_configured sin singleton, actualización atómica de diagnóstico con comprobación de versión; conservar secreto ante fallos temporales (depende de T007, T012 y T017).
- [x] T021 [US3] Completar consulta y sustitución en internal/web/cloudflare.go: metadatos y último diagnóstico sin secreto, scope candidate/stored diferenciado, 409 conflict para resultados obsoletos y 503 ante clave errónea; candidato fallido no altera configuración ni diagnóstico guardados (depende de T020).
- [x] T022 [US3] Añadir estado guardado, última comprobación, sustitución y acción revalidar en web/templates/cloudflare.html y web/static/cloudflare.js; no precargar secreto ni reutilizar resultados antiguos para el nuevo token o zonas (depende de T021).
- [x] T023 [US3] Validar cifrado, nonce diferente por escritura, clave errónea, migración repetida y preservación de datos en internal/store/cloudflare_test.go; verificar candidato fallido, revalidación, versiones obsoletas, actualización de diagnóstico y ausencia de secreto en internal/web/cloudflare_revalidate_test.go (depende de T022).

Checkpoint: mantenimiento validado; el estado guardado conserva la advertencia de edición no verificada.

## Phase 6: Polish & Cross-Cutting Concerns

- [x] T024 Documentar variable de cifrado, reinicio, volumen y copia segura de clave externa, selección sin máximo de zonas y limitación real de activación en README.md, .env.example y compose.yaml sin valores de secreto; no incluir rotación automatizada ni funciones ajenas al alcance.
- [x] T025 Ejecutar npm run build:css, go test ./... y go vet ./...; comprobar autenticación, origen inválido, configure con más de 20 zonas y cuerpo superior a 4096 bytes aceptado, otras rutas con cuerpos mayores de 4096 bytes rechazados y rechazo de campos desconocidos en internal/web/cloudflare_test.go; registrar resultados reales y límites en specs/002-cloudflare-token/validation.md.
- [x] T026 Ejecutar escenarios manuales de specs/002-cloudflare-token/quickstart.md: teclado, estados accesibles, progreso, campo vacío tras envío y ausencia de secretos; actualizar specs/002-cloudflare-token/validation.md distinguiendo lo no ejecutado. Regenerar specs/002-cloudflare-token/tasks.html con scripts/tasks-html.cjs tras actualizar casillas.

## Dependencies & Execution Order

Setup T001 → T002; fundamentos T003 y T004 pueden realizarse en paralelo. T005 depende de T004; T006 puede avanzar tras T003 y en paralelo con T005/T008; T007 espera T003/T005/T006; T008 espera T002/T003. US1 espera fundamentos; US2 reutiliza validación de US1; US3 espera diagnóstico de US2 y persistencia. Cierre espera las tres historias.

Grafo de historias: fundamentos → US1 → US2 → US3 → cierre. No ejecutar historias completas en paralelo: comparten handlers y frontend. La posibilidad de comprobar cada historia de forma aislada utiliza fixtures, sin eliminar dependencias de implementación.

## Parallel Examples

- Fundamentos: T003 y T004 sobre archivos distintos; tras T004, T005 puede avanzar junto a T008 si T002/T003 están completos.
- US1: una vez estables los contratos, revisar los escenarios de transporte de T015 y el formulario de T013 en archivos diferentes; integrar y ejecutar T015 después de T014.
- US2: preparar los casos de T019 mientras se redacta el catálogo T016; ejecutar la validación después de T018.
- US3: preparar casos de almacenamiento T023 mientras se implementa T020; ejecutar la tarea completa después de T022. No marcar esas tareas completas antes de verificar sus dependencias.

## Implementation Strategy

Implementar alta con advertencia US1, diagnóstico US2 y mantenimiento US3. Cada fase requiere validación proporcional. No crear commits, PR, publicar ni desplegar sin autorización específica; antes de una PR se requieren ambas revisiones de AGENTS.md.

## Traceability

FR-001: T012/T025; FR-002: T009/T011/T013/T021; FR-003/004/007: T003/T008/T010/T015; FR-005: T003/T011/T019; FR-006/011: T016-T019; FR-008: T014/T017/T026; FR-009: T004-T007/T014/T023; FR-010: T020-T023; FR-012: T024-T026. SC-001/002/004: T019/T026; SC-003: T015/T019; SC-005: T015/T023/T026.

## Evidencia de ejecución

Implementación y comprobaciones registradas en validation.md. La validación manual de T026 se sustituyó por Chromium automatizado con respuestas simuladas y regresión contra servidor real; no se usó lector de pantalla humano ni Cloudflare real.
