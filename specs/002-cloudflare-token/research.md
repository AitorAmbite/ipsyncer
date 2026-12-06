# Research: Cloudflare

Investigación documental: 2026-12-06. Sin credenciales reales ni llamadas autenticadas.

## Validez y permisos

**Decision**: Permitir guardar con advertencia persistente únicamente cuando credencial, lectura de zonas y lectura DNS estén verificadas para todas las zonas elegidas y solo DNS Edit siga no verificable. No declarar Preparado; denegaciones, otras incertidumbres y resultados parciales bloquean el guardado.
**Rationale**: Verify devuelve estado e ID, no políticas. Token Details devuelve políticas pero exige API Tokens Read/Write, fuera de FR-003. La lectura funciona con Read y Edit y no los distingue. No hay ensayo de escritura sin efectos documentado.
**Alternatives considered**: Pedir administración de tokens aumenta privilegios y contradice la spec; modificar un registro y revertirlo tiene efectos externos; una escritura inválida o idéntica no es prueba contractual segura; confiar en una declaración del usuario no verifica permisos. Se descartan todas.

Fuentes oficiales:
- https://developers.cloudflare.com/fundamentals/api/get-started/create-token/ — verify y semántica Read/Edit.
- https://developers.cloudflare.com/api/go/resources/user/subresources/tokens/methods/get/ — políticas y permisos de introspección.
- https://developers.cloudflare.com/api/resources/accounts/subresources/tokens/methods/get/ — equivalente de cuenta.
- https://developers.cloudflare.com/fundamentals/api/reference/permissions/ — catálogo y alcances.

Conclusión: no es una incógnita técnica pendiente. Es una limitación funcional: los tokens mínimos nunca alcanzan Preparado en este diseño.

## Tokens de usuario y cuenta

**Decision**: Tipo explícito y account ID para cuenta; verificar por la ruta correspondiente. No interpretar un fallo de la ruta de usuario como token de cuenta inválido.
**Rationale**: Cloudflare separa ambos recursos.
**Alternatives considered**: Autodetección por fallos puede producir diagnósticos falsos. Fuente: https://developers.cloudflare.com/fundamentals/api/get-started/account-owned-tokens/

## Protección y persistencia

**Decision**: AES-GCM de biblioteca estándar con clave externa y migración SQLite aditiva, funciones pequeñas sobre database/sql.
**Rationale**: Cumple FR-009 sin nuevas dependencias y reutiliza almacenamiento existente.
**Alternatives considered**: Texto plano incumple spec; servicio externo de secretos y ORM añaden infraestructura innecesaria.

## Interfaz y límites

**Decision**: HTML servidor, JavaScript externo, respuestas sanitizadas por catálogo local y deadline global. Paginación completa de zonas para selección; configuración sin máximo funcional de zonas, limitación explícita de esta primera versión.
**Rationale**: Respeta stack. Sin máximo funcional de zonas ni páginas; presupuesto temporal y límites por respuesta controlan recursos. Listados parciales no autorizan guardado.
**Alternatives considered**: SPA, persistencia de candidatos y trabajos asíncronos no son necesarios para un flujo de menos de 30 segundos.
