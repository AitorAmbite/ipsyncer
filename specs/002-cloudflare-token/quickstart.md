# Guía de validación prevista

Este documento describe comprobaciones para después de implementar; actualmente no están ejecutadas ni existen las rutas nuevas.

## Preparación

Usar el arranque local y autenticación documentados en README.md, Go fijado en go.mod y dependencias npm instaladas para CSS. Configurar IPSYNCER_CLOUDFLARE_ENCRYPTION_KEY con 32 bytes aleatorios codificados en base64, fuera del repositorio y distinta del secreto JWT. Mantener volumen SQLite y clave protegidos. No pegar tokens en comandos, capturas ni informes.

## Comandos tras implementar

```sh
npm run build:css
go test ./...
go vet ./...
```

## Escenarios

1. Sin sesión, abrir /settings/cloudflare: redirección; consultar /api/cloudflare: 401 JSON.
2. Entrar y abrir configuración. Sin clave, explicación recuperable; login y dashboard siguen funcionando.
3. Con proveedor simulado en pruebas, descubrir y elegir zonas, validar candidato. Tokens inválidos y denegaciones muestran causas sanitizadas.
4. Lectura correcta con token mínimo: DNS Edit «No verificable», saved=true con advertencia persistente si solo DNS Edit no es verificable; nunca Preparado. Este es el resultado esperado también con un token real correctamente configurado para DNS.
5. Simular timeout, 429 y paginación parcial: explicación temporal antes de 30 segundos, sin afirmar permisos ausentes.
6. Con fixture de almacenamiento y proveedor de pruebas con lectura verificada y edición no verificable, verificar cifrado y sustitución atómica; un candidato fallido y una respuesta obsoleta conservan el anterior. Esta fixture no implica que Cloudflare proporcione esa evidencia en producción.
7. Comprobar que el token sigue enmascarado al consultar zonas, incluso si falla la consulta, y que el campo se vacía al enviar la solicitud de guardado o al abandonar la página. Verificar la ausencia del token en respuestas, mensajes y registros. Comprobar teclado, lector de estados y mensajes sin depender del color.
8. Repetir pruebas existentes de login/dashboard y migración. El transporte de prueba debe fallar ante cualquier escritura externa.

Una validación manual opcional con credencial real solo hace lecturas. No requiere ni autoriza modificar DNS. Contratos y entidades: contracts/http.md y data-model.md.

9. Seleccionar más de 20 zonas y comprobar guardado con advertencia si todas las lecturas se verifican; nunca truncar. Simular timeout frontend y respuesta tardía: mostrar error recuperable, descartar respuesta obsoleta y consultar metadatos antes de reintentar guardado.
