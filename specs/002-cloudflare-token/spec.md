# Feature Specification: Token de Cloudflare y validación de permisos

**Feature Branch**: Rama actual; esta fase no crea una rama.
**Created**: 2026-12-06
**Status**: Draft
**Input**: Añadir el token de Cloudflare, verificar todos los permisos necesarios y avisar claramente en el frontend cuando falten.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Añadir y comprobar el token (Priority: P1)

Como usuario autenticado quiero introducir mi token y conocer si permite trabajar con las zonas DNS que deseo gestionar.

**Why this priority**: Evita configurar una integración que después no pueda operar.
**Independent Test**: Introducir una credencial válida y comprobar su estado y alcance sin modificar registros DNS.

**Acceptance Scenarios**:

1. **Given** una sesión válida, **When** el usuario abre la configuración de Cloudflare, **Then** puede introducir un token oculto y consultar los permisos requeridos y su alcance.
2. **Given** un token con los permisos requeridos sobre las zonas elegidas, **When** termina la comprobación, **Then** se guarda con advertencia persistente si solo DNS Edit queda sin verificar y se muestra el resultado de cada permiso y la fecha de comprobación.
3. **Given** un token inválido, caducado o revocado, **When** se comprueba, **Then** aparece un mensaje comprensible y no se activa la integración.

### User Story 2 - Entender y corregir permisos insuficientes (Priority: P1)

Como usuario quiero saber qué permiso o acceso a zona falta y cómo corregirlo.

**Why this priority**: Un error genérico no permite resolver la configuración.
**Independent Test**: Comprobar tokens con lectura insuficiente, edición insuficiente y alcance de zona incorrecto.

**Acceptance Scenarios**:

1. **Given** una carencia confirmada, **When** se muestra el resultado, **Then** se identifica el permiso, la zona afectada cuando se conozca y la acción para corregirlo en Cloudflare y repetir la comprobación.
2. **Given** lectura disponible pero edición no demostrada, **When** termina la comprobación, **Then** la edición figura como «No verificable» y no se presenta la integración como preparada.
3. **Given** varias carencias confirmadas, **When** termina la comprobación, **Then** se muestran todas las identificadas, sin ocultarlas tras el primer error.
4. **Given** una zona sin acceso, **When** la causa no puede distinguirse de un permiso insuficiente, **Then** se explica esa incertidumbre sin afirmar que se conoce el permiso concreto ausente.

### User Story 3 - Revalidar y sustituir la credencial (Priority: P2)

Como usuario quiero volver a comprobar o sustituir el token sin perder una configuración funcional por un intento fallido.

**Why this priority**: Los permisos pueden cambiar después del alta.
**Independent Test**: Sustituir un token válido por uno inválido y revalidar una credencial cuyo acceso ha cambiado.

**Acceptance Scenarios**:

1. **Given** una configuración guardada, **When** se vuelve a abrir, **Then** se ve su estado y última comprobación, sin recuperar el secreto.
2. **Given** un token guardado, **When** falla la validación de su sustituto, **Then** el anterior se conserva y se distingue el resultado del candidato del estado guardado.
3. **Given** permisos retirados después del alta, **When** se revalida, **Then** se actualiza el estado y se impide considerar la integración preparada.

### Edge Cases

- Campo vacío o compuesto solo de espacios: error local y sin petición a Cloudflare.
- Tiempo agotado, desconexión, límite de peticiones o fallo de Cloudflare: resultado temporal no verificable y opción de reintentar; nunca «faltan permisos» por inferencia.
- Cero zonas accesibles: informar y solicitar revisar alcance; no concluir que existe acceso global.
- Token limitado a ciertas zonas: evaluar únicamente las zonas seleccionadas y no exigir acceso a toda la cuenta.
- Cambios de token o zonas durante una comprobación: un resultado antiguo no valida la nueva configuración.
- Respuesta parcial: conservar el detalle comprobado y señalar explícitamente lo pendiente.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: La configuración y sus acciones deben estar restringidas a usuarios autenticados conforme al modelo de acceso existente.
- **FR-002**: Permitir introducir, guardar y sustituir una credencial de Cloudflare y seleccionar las zonas que se quieren gestionar entre las accesibles. Se asume una credencial por instalación. No existe máximo funcional de zonas; no truncar selecciones ni resultados silenciosamente.
- **FR-003**: El conjunto requerido para este alcance será lectura de zonas y lectura y edición de sus registros DNS. La interfaz debe mostrar los nombres equivalentes de Cloudflare: Zone / Zone / Read y Zone / DNS / Edit; edición incluye lectura DNS. No exigir permisos de administración de tokens ni acceso global.
- **FR-004**: Comprobar por separado validez de la credencial, permisos requeridos y alcance sobre cada zona seleccionada. Un token activo o una lectura correcta no demuestran permiso de edición.
- **FR-005**: Cada comprobación debe indicar «Verificado», «Falta permiso o acceso» o «No verificable», con explicación. Solo declarar «Preparado» cuando todas las capacidades y zonas requeridas estén verificadas. Permitir guardar con advertencia persistente si la única incertidumbre es DNS Edit y están verificadas la credencial y las lecturas de zonas y DNS para todas las zonas elegidas. No presentar esa configuración como completamente verificada. Cualquier denegación, otra incertidumbre o comprobación parcial impide guardar.
- **FR-006**: Cuando exista evidencia de un permiso ausente, mostrar su nombre, operación afectada y pasos para corregirlo y revalidar. Si la evidencia solo confirma denegación, describir las posibles causas sin inventar un diagnóstico exacto.
- **FR-007**: La comprobación no debe crear, editar ni borrar registros DNS ni alterar configuración en Cloudflare. El plan debe demostrar cómo verificar edición sin efectos externos; si Cloudflare no proporciona evidencia suficiente, debe conservarse el estado «No verificable» y explicarse la limitación.
- **FR-008**: Mostrar progreso, impedir envíos duplicados y concluir cada intento con un resultado o error recuperable en un máximo de 30 segundos. El frontend cancela cada petición a los 30 segundos con error recuperable, limpia progreso y descarta respuestas tardías o de candidatos anteriores. Un timeout de guardado exige consultar el estado antes de reintentar. Los mensajes deben ser textuales y accesibles sin depender exclusivamente del color.
- **FR-009**: Guardar el token de forma cifrada, con el secreto de protección fuera de los datos persistidos y del repositorio. No devolver el token guardado al navegador ni incluirlo en registros, mensajes, URLs o resultados de comprobación. Al consultar zonas, mantener el token enmascarado en el campo para poder corregirlo o reintentar. Vaciar el campo al enviar la solicitud de guardado o al abandonar la página.
- **FR-010**: Conservar la configuración anterior cuando falle un candidato y permitir revalidar la credencial guardada. Mostrar fecha y alcance de la última comprobación, sin prometer vigencia permanente.
- **FR-011**: Distinguir errores de credencial, permisos o alcance y fallos temporales del proveedor. Sanitizar las respuestas externas antes de mostrarlas.
- **FR-012**: Esta fase no incluye sincronización de IP, edición de DNS, tareas periódicas ni gestión de múltiples credenciales. Debe preservar login y dashboard existentes y no mostrar datos simulados.

### Key Entities

- **Configuración Cloudflare**: Credencial protegida activa y zonas elegidas.
- **Resultado de validación**: Fecha, configuración evaluada, estado global y detalle por capacidad y zona; sin el secreto.
- **Capacidad requerida**: Operación necesaria, permiso correspondiente, evidencia y resultado de comprobación.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: En todos los escenarios de aceptación, el usuario distingue una configuración preparada de una incompleta o no verificable.
- **SC-002**: El 100 % de las carencias confirmadas en los escenarios de prueba se muestra con nombre, alcance conocido y acción correctiva.
- **SC-003**: Ningún escenario de solo lectura, token activo o fallo temporal produce un falso estado «Preparado».
- **SC-004**: Cada intento concluye en 30 segundos como máximo, incluyendo indisponibilidad del proveedor.
- **SC-005**: Las comprobaciones producen cero cambios en Cloudflare y cero exposiciones del token en vistas, resultados o registros.

## Assumptions

- Se reutiliza la autenticación existente y el alcance DNS de IpSyncer; esta funcionalidad amplía la fase anterior, que excluía Cloudflare.
- Una credencial por instalación y selección explícita de zonas constituyen el alcance inicial, sin introducir nuevos roles.
- La capacidad de demostrar edición sin modificar DNS es una dependencia que debe resolverse en el plan antes de implementar. La incertidumbre nunca se transforma en éxito.
- La comprobación se ejecuta al guardar o a petición del usuario; la vigilancia automática queda fuera.

## Referencias

- Permisos y alcance: https://developers.cloudflare.com/fundamentals/api/reference/permissions/
- Creación de tokens y significado de Edit y Read: https://developers.cloudflare.com/fundamentals/api/get-started/create-token/
- Diagnóstico: https://developers.cloudflare.com/fundamentals/api/troubleshooting/

## Decisiones aprobadas

Se permite persistir con advertencia cuando únicamente DNS Edit no es verificable. No se requiere confirmación adicional por guardado. No hay máximo de zonas; si el presupuesto temporal impide comprobar todas, informar resultado parcial y no guardar. Validar selección superior a 20 zonas, timeout y respuestas tardías.
