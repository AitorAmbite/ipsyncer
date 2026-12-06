# Implementation Plan: Token de Cloudflare

**Branch**: `t3/cloudflare-token-permissions-spec` | **Date**: 2026-12-06 | **Spec**: [spec.md](spec.md)

## Summary

Permitir guardar con advertencia persistente únicamente cuando credencial, lectura de zonas y lectura DNS estén verificadas para todas las zonas elegidas y solo DNS Edit siga no verificable. No declarar Preparado; denegaciones, otras incertidumbres y resultados parciales bloquean el guardado.

## Technical Context

**Language/Version**: Go 1.26.0; JavaScript nativo para formularios.
**Primary Dependencies**: Gin 1.12.0, modernc.org/sqlite 1.44.3, HTML Go, Tailwind 4.3.3; net/http y crypto de Go. Sin nuevas dependencias.
**Storage**: SQLite existente, migración aditiva idempotente y transaccional.
**Testing**: testing, httptest y base temporal; comprobación manual accesible del formulario.
**Target Platform**: Linux en Docker, volumen SQLite existente.
**Project Type**: Aplicación web servida desde Go.
**Performance Goals**: Resultado completo o recuperable antes de 30 segundos.
**Constraints**: Sin mutaciones externas, secretos en respuestas ni falsos positivos; conservar CSP, sesiones y protección de origen existentes.
**Scale/Scope**: Una configuración por instalación; zonas elegidas explícitamente, paginación del proveedor y presupuesto temporal común.

## Constitution Check

Antes de investigación y después del diseño: cumple stack, KISS, DRY y preservación de contratos. Un cliente net/http pequeño evita SDK y nuevas capas. Una función central define capacidades y agrega resultados; no duplicar reglas en JavaScript. No hay excepciones constitucionales. La revisión de seguridad y código previa a PR sigue pendiente y no forma parte de esta fase. No se publica ni implementa.

## Project Structure

```text
internal/cloudflare/        cliente de consultas y evaluación de capacidades
internal/store/             configuración protegida y migración 002
internal/config/            clave externa opcional de cifrado
internal/web/               handlers, rutas protegidas y pruebas HTTP
web/templates/cloudflare.html
web/static/cloudflare.js
specs/002-cloudflare-token/
  plan.md
  research.md
  data-model.md
  contracts/http.md
  quickstart.md
```

**Structure Decision**: Ampliar paquetes existentes; un único paquete Cloudflare aísla protocolo externo y diagnóstico. Archivos nuevos y modificaciones se concretarán en tareas.

## Phase 0 — Research

Investigación completada en [research.md](research.md). La limitación de edición está resuelta como resultado no verificable, permitido expresamente por FR-007. No se propone simular escritura ni exigir más privilegios. Los tokens de cuenta usan una ruta de verificación distinta; el formulario permite elegir tipo y solicitar account ID únicamente para cuenta, como metadato técnico necesario.

## Phase 1 — Design

1. Cliente HTTP con origen fijo `https://api.cloudflare.com/client/v4`, redirecciones desactivadas, Bearer solo en cabecera, contexto total de 25 segundos y límites de cuerpo. Nunca aceptar URL proporcionada por el navegador. Paginar zonas hasta completar o agotar presupuesto; una respuesta parcial nunca demuestra acceso completo. No recuperar contenidos DNS: basta lectura limitada por zona para probar lectura.
2. Verificar token según tipo, listar zonas y comprobar lectura de cada zona elegida. Comprobaciones dependientes fallidas producen resultados pendientes/no verificables, sin consultas innecesarias. Un 403 señala denegación, no identifica por sí solo un permiso ausente; 429, 5xx y timeout son temporales. DNS Edit queda no verificable siempre en este alcance. Prohibir métodos externos distintos de GET.
3. Descubrir zonas enviando token, seleccionar sin máximo funcional de zonas y reenviar candidato completo. Campo vacío tras envío; secreto solo en memoria durante selección, nunca localStorage, y limpiado al terminar, fallar o navegar. Procesar JSON de configure de forma incremental, sin límite fijo de bytes o elementos que introduzca un máximo indirecto de zonas; validar elementos, cancelación y deadline. Conservar 4096 bytes para las otras rutas JSON. Paginar descubrimiento hasta completarlo o agotar el tiempo, sin truncamiento silencioso.
4. Cada guardado ejecuta de nuevo la validación del candidato completo; no confiar en resultados del navegador ni en un identificador de validación reutilizable. Persistir si credencial, lectura de zonas y lectura DNS están verificadas para todas las zonas elegidas y la única incertidumbre es DNS Edit. Guardar con advertencia persistente; no declarar Preparado. Cualquier otra incertidumbre, denegación o resultado parcial impide guardar y conserva la configuración anterior.
5. Revalidación carga la credencial solo en servidor y actualiza el diagnóstico con control optimista de versión. Las consultas externas se ejecutan fuera de transacciones. Al guardar o revalidar, comprobar versión dentro de la transacción; rechazar resultados obsoletos con 409. No borrar configuración por errores temporales.
6. Cifrado AES-256-GCM con nonce aleatorio por escritura, versión de formato y AAD constante ligada al singleton. Variable nueva `IPSYNCER_CLOUDFLARE_ENCRYPTION_KEY`, base64 de 32 bytes aleatorios, distinta de JWT. Ausencia permite arrancar login/dashboard pero deshabilita configuración con explicación; formato inválido configurado falla arranque. Clave errónea nunca sobreescribe datos. Documentar copia segura conjunta de clave externa y volumen; rotación automatizada fuera del alcance.
7. Página HTML y JS externo bajo CSP actual, input password, mensajes mediante textContent, estados con texto y aria-live, progreso y bloqueo de doble envío. Al recibir resultado limpiar el campo y memoria; repetir alta exige reintroducir token. Reutilizar requireSession, jsonPost, noStore y formato apiError. Consultas de lectura no requieren origen; todas las operaciones POST sí.

Los contratos están en [contracts/http.md](contracts/http.md) y el estado en [data-model.md](data-model.md).

## Verification Strategy

Probar matriz de token inválido, revocado, lectura correcta sin evidencia de edición, denegación ambigua, zona fuera de alcance, paginación parcial, timeout y 429/5xx. El transporte de pruebas rechaza cualquier método externo diferente de GET. Probar cifrado, nonce, clave errónea, migración repetida y preservación del singleton frente a fallo o versión obsoleta. Pruebas HTTP distinguen HTML y JSON, sesiones, origen, límites y ausencia del token. Verificar login y dashboard con la suite existente. No requiere tokens reales. Guía: [quickstart.md](quickstart.md).

## Complexity Tracking

Sin violaciones. No se añaden colas, trabajos periódicos, SDK, ORM ni sistema de gestión de secretos.

## Estado y límite de producto

Permitir guardar con advertencia persistente únicamente cuando credencial, lectura de zonas y lectura DNS estén verificadas para todas las zonas elegidas y solo DNS Edit siga no verificable. No declarar Preparado; denegaciones, otras incertidumbres y resultados parciales bloquean el guardado.

Frontend: AbortController y plazo de 30 segundos por petición; cancelación al navegar o cambiar candidato, mensaje recuperable y descarte de respuestas tardías por ID. Si configure agota tiempo, consultar metadatos antes de reintentar porque el guardado podría haberse completado.
