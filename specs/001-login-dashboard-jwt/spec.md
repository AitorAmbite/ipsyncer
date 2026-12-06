# Feature Specification: Login JWT y dashboard DDNS

**Feature Branch**: Sin crear; se conserva la rama actual.
**Created**: 2026-12-06
**Status**: Draft — lista para planificación
**Input**: Crear login básico con JWT y dashboard basados en «Panel DDNS.html», sin datos mock y con estados vacíos.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Acceder con credenciales reales (Priority: P1)

Como administrador quiero iniciar sesión para acceder al panel privado.

**Why this priority**: El dashboard y sus datos requieren autenticación real.
**Independent Test**: Con una cuenta configurada, probar acceso correcto e incorrecto sin depender de datos DNS.

**Acceptance Scenarios**:

1. **Given** una cuenta real configurada, **When** envío usuario y contraseña válidos, **Then** se establece una sesión JWT y accedo al dashboard.
2. **Given** credenciales incorrectas, **When** intento entrar, **Then** permanezco en login y veo un mensaje genérico sin revelar si el usuario existe.
3. **Given** campos vacíos, **When** envío el formulario, **Then** se muestran errores accesibles y no se inicia sesión.
4. **Given** que no existe `admin` y hay contraseña inicial configurada, **When** inicializo la aplicación, **Then** se crea una única cuenta `admin` con contraseña almacenada mediante hash.
5. **Given** que `admin` ya existe, **When** inicializo o reinicio la aplicación, **Then** no se crea otra cuenta ni se modifican sus credenciales o datos, aunque cambie la contraseña inicial configurada.
6. **Given** una contraseña escrita, **When** pulso Mostrar/Ocultar, **Then** cambia su visibilidad sin enviar el formulario.

### User Story 2 - Consultar el dashboard sin datos inventados (Priority: P1)

Como administrador autenticado quiero ver el panel de registros DNS y distinguir ausencia de datos de errores.

**Why this priority**: Es la segunda página solicitada y debe resultar útil incluso sin integraciones.
**Independent Test**: Abrir el dashboard con almacenamiento vacío y comprobar que no aparecen filas ni métricas ficticias.

**Acceptance Scenarios**:

1. **Given** ningún registro disponible, **When** abro el dashboard, **Then** veo la estructura del panel y «No hay registros DNS disponibles», sin filas de ejemplo.
2. **Given** ninguna IP ni comprobación real, **When** veo el resumen, **Then** aparece «Sin datos», sin IP, fechas ni estados de éxito inventados.
3. **Given** registros reales disponibles, **When** consulto el panel, **Then** las filas y resúmenes proceden exclusivamente de esos registros; buscar y filtrar por zona restringen los resultados reales.
4. **Given** un fallo de lectura, **When** cargo el panel, **Then** veo un error recuperable, distinto del estado vacío, sin sustituirlo por datos demo.
5. **Given** filtros sin coincidencias, **When** consulto la tabla, **Then** veo «Ningún registro coincide con el filtro».

### User Story 3 - Proteger y cerrar la sesión (Priority: P1)

Como administrador quiero que el acceso privado finalice cuando cierro sesión o caduca mi acceso.

**Why this priority**: Completa el comportamiento del login básico.
**Independent Test**: Intentar acceder a páginas y datos privados sin sesión, con un token alterado y después de cerrar sesión.

**Acceptance Scenarios**:

1. **Given** ausencia de sesión o JWT inválido/caducado, **When** solicito el dashboard, **Then** se solicita iniciar sesión sin mostrar contenido privado.
2. **Given** esa misma condición, **When** solicito datos privados, **Then** recibo una respuesta JSON de acceso no autorizado.
3. **Given** sesión válida, **When** cierro sesión, **Then** se elimina el acceso del navegador y volver atrás o recargar no revela contenido privado.

### Edge Cases

- Doble envío del login: impedir envíos simultáneos y recuperar el botón al terminar.
- Servicio no disponible: conservar el usuario, no la contraseña, y permitir reintentar.
- Sesión caducada durante una consulta: volver al login con un aviso comprensible.
- Base vacía: contadores conocidos de colecciones vacías pueden mostrar 0; magnitudes desconocidas muestran «Sin datos».
- Si no existe el usuario `admin`, crearlo al inicializar la aplicación con una contraseña proporcionada mediante configuración segura. Si falta esa contraseña, informar del error sin crear una cuenta con contraseña predeterminada ni permitir acceso anónimo.
- Si `admin` ya existe, no duplicarlo ni modificar su contraseña o datos; reiniciar la aplicación debe conservar la cuenta existente.
- Nombres largos y pantalla estrecha: mantener legibilidad y desplazamiento horizontal de la tabla sin desbordar toda la página.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Implementar únicamente login y dashboard protegidos, con textos en español.
- **FR-002**: Usar el adjunto como referencia visual: fondo oscuro azul marino, superficies oscuras, bordes discretos, esquinas casi rectas, acento azul, tipografía Inter o equivalente y monoespaciada para IP y valores DNS.
- **FR-003**: El login tendrá marca, tarjeta centrada, título, usuario, contraseña, control Mostrar/Ocultar y botón real de envío «Entrar». No bastará un enlace al dashboard.
- **FR-004**: El dashboard conservará la jerarquía lateral/contenido, encabezado «Registros DNS», tarjetas de IP pública, registros vigilados, sincronizados y pendientes, búsqueda, filtro de zona y tabla con Vigilar, Nombre, Tipo, Contenido, Proxy, TTL y Estado.
- **FR-005**: No incluir mocks, semillas demo, IP de ejemplo, dominios ficticios, tokens, actividad, fechas o estados de sincronización simulados en ejecución. Los datos del adjunto son exclusivamente ilustrativos.
- **FR-006**: Si todavía no hay una fuente real implementada, devolver colecciones vacías y valores desconocidos explícitos. No implementar Cloudflare, detección de IP, vigilancia ni sincronización en esta fase.
- **FR-007**: Omitir «Simular cambio de IP». Los controles de sincronización o vigilancia sin servicio real deberán estar deshabilitados con explicación; nunca simular éxito. No crear páginas adicionales para enlaces laterales del adjunto.
- **FR-008**: Autenticar usuario y contraseña en el servidor con contraseña almacenada mediante hash adaptativo, sin cuentas o claves predeterminadas. Al inicializar la aplicación, crear automáticamente la cuenta con nombre de usuario `admin` únicamente si no existe, usando una contraseña inicial suministrada mediante configuración segura y guardando solo su hash. Si ya existe, conservarla sin modificar su contraseña ni sus datos. La inicialización debe ser idempotente y evitar duplicados incluso ante ejecuciones concurrentes. Documentar la configuración necesaria sin registro público.
- **FR-009**: Emitir JWT firmado al validar credenciales; verificar firma, algoritmo permitido, emisor, audiencia y caducidad en cada petición protegida. Rechazar tokens alterados, sin firma o caducados. Secretos de firma externos al repositorio y sin exposición al cliente o registros.
- **FR-010**: Transportar el JWT en cookie HttpOnly, Secure en HTTPS y SameSite restrictivo; no almacenarlo en localStorage ni exponerlo al código del navegador. Proteger las operaciones con efectos frente a CSRF.
- **FR-011**: Como valor inicial, la sesión caducará a los 60 minutos, sin renovación automática. Omitir «Mantener sesión» y recuperación de contraseña en esta fase. El cierre eliminará la cookie; un JWT sustraído podrá seguir válido hasta caducar, limitación explícita de este alcance básico sin revocación global.
- **FR-012**: Limitar intentos repetidos de acceso, devolver errores genéricos y no registrar contraseñas ni JWT. Las respuestas privadas no deberán almacenarse en cachés compartidas ni quedar visibles tras cerrar sesión.
- **FR-013**: Distinguir carga, vacío, error y datos disponibles. Las métricas se derivarán de una misma fuente real y no se presentará sincronización activa sin servicio que la ejecute.
- **FR-014**: Formularios y navegación utilizables con teclado, etiquetas asociadas, foco visible, errores anunciables y diseño adaptable desde 360 px. La tabla podrá desplazarse horizontalmente.
- **FR-015**: Respetar la constitución: Go, Gin, SQLite, HTML del servidor, JSON para datos, Tailwind CSS v4 y Docker con persistencia. El plan concretará dependencias y construcción sin introducir una SPA.

- **FR-016**: La suite automatizada DEBE alcanzar como mínimo un 80 % de cobertura global de sentencias del código Go de producción, incluyendo cmd/ipsyncer e internal/. Medir todos los paquetes de aplicación, también los que no tengan tests directos. Excluir únicamente archivos generados, dependencias externas y recursos estáticos; no excluir lógica de aplicación para alcanzar el umbral. La verificación DEBE fallar por debajo del 80 %. La cobertura no sustituye los escenarios de aceptación ni la comprobación de la interfaz.

### Key Entities

- **Cuenta**: Identidad real autorizada, nombre de usuario único y hash de contraseña; sin gestión de cuentas desde la web en esta fase.
- **Sesión**: Identidad autenticada y periodo de validez representados mediante JWT; sin incluir secretos de proveedores.
- **Resumen del dashboard**: IP y fecha de comprobación opcionales, contadores derivados y disponibilidad de datos.
- **Registro DNS**: Proyección de solo lectura con zona, nombre, tipo, contenido, proxy, TTL y estado conocido; lista vacía mientras no exista fuente real.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Una cuenta configurada puede entrar, consultar el dashboard y salir; las tres operaciones se verifican de extremo a extremo.
- **SC-002**: El 100 % de accesos privados probados sin sesión, con sesión caducada o manipulada se rechazan.
- **SC-003**: Con almacenamiento vacío aparecen cero filas ficticias, cero IP inventadas y cero mensajes falsos de sincronización satisfactoria.
- **SC-004**: Login y dashboard permiten completar su navegación con teclado y a anchos de 360 y 1440 px, sin desbordamiento de página salvo el desplazamiento interno previsto de la tabla.
- **SC-005**: Las pruebas de lectura vacía, fallo de lectura y filtro sin coincidencias muestran tres mensajes diferenciados.

- **SC-006**: La ejecución automatizada de la suite genera un informe reproducible de cobertura global de sentencias de al menos el 80 %, y la comprobación devuelve error si el resultado es inferior.

## Assumptions

- La petición autoriza redactar la especificación; la implementación del login JWT queda incluida como trabajo exigido por esta spec para la fase de implementación.
- La cuenta administradora inicial se llama `admin` y se crea automáticamente solo si no existe. Su contraseña inicial se proporciona mediante configuración segura, nunca mediante un valor predeterminado en el código. No se incluyen registro, roles, recuperación, MFA ni OAuth en este primer alcance.
- La referencia utiliza la marca «Azur DDNS»; se adapta a «IpSyncer», nombre del proyecto.
- El adjunto empaqueta dos vistas y lógica demostrativa. Se reutiliza su intención visual, no su runtime, credenciales ni datos de demostración.
- La integración Cloudflare, gestión de tokens, sincronización periódica y demás páginas serán funcionalidades posteriores. No mostrar afirmaciones sobre cifrado de tokens ni chequeos cada cinco minutos mientras esas capacidades no existan.
