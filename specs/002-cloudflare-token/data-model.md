# Data Model

## cloudflare_config — singleton

- id: siempre 1.
- version: entero creciente para concurrencia optimista.
- token_kind: user o account; account_id obligatorio solo para account.
- ciphertext, nonce, encryption_version: secreto protegido, nunca serializado.
- zones_json: lista de IDs y nombres, una o más, sin duplicados.
- last_checked_at: instante UTC nullable.
- validation_json: resultados sanitizados, sin respuestas externas completas ni datos DNS.

Migración aditiva idempotente dentro del mecanismo existente; no alterar tabla users. Escritura y resultados atómicos. No persistir candidatos fallidos ni su secreto.

## Resultado de validación

- scope: candidate o stored; config_version para stored.
- checked_at UTC; status: ready, saved_with_warning, incomplete, unverifiable o invalid.
- checks: capability (credential, zone_read, dns_read, dns_edit), zone_id opcional, status (verified, denied, unverifiable), code y mensaje local.
- partial: indica resultado incompleto por presupuesto o proveedor.

Agregación: invalid ante credencial inválida; incomplete ante denegación; unverifiable ante resultados parciales u otra incertidumbre. saved_with_warning cuando solo DNS Edit es no verificable y todas las lecturas y credencial están verificadas; ready solo si todo está verified. Guardar admite ready o saved_with_warning; jamás describir este último como completamente verificado.

## Transiciones

Sin configuración → candidato → comprobación → guardado con advertencia si solo DNS Edit queda sin verificar; en los demás casos fallidos, diagnóstico sin persistencia. Sustitución satisfactoria aplica la misma regla.

Configuración existente → revalidar → actualizar diagnóstico si coincide versión. Candidato fallido no altera la configuración. Conflicto de versión descarta resultado obsoleto. Sin eliminación ni historial de tokens en este alcance.
