# Revisiones previas a PR — Sincronización DNS de Cloudflare

## Referencias y alcance

- Rama de destino `main`, verificada como predeterminada en GitHub. Su SHA y el merge-base local coinciden en `1e308987bfed9bb10549cfcabe4092210c371146`.
- Rama de origen `t3/levantar-servicio`. El contenido revisado se confirmó en `9ffe12b5811b5f10470536a48e331bc3e31d4a7f`.
- Diff revisado desde el merge-base, con los cambios locales preparados, sin preparar y los archivos nuevos de la PR. Los 48 archivos cubren sincronización DNS automática y manual, persistencia SQLite, Registros DNS y Ajustes, el formulario Cloudflare y los artefactos de Spec Kit. Se excluye este informe de la revisión recursiva.
- Huella SHA-256 del manifiesto final `6099bb34f4cb17ef76f93edcb7119e5d65b24baf25bc653c53637211fe6777a9`. El manifiesto es JSON UTF-8 ordenado por ruta, con claves ordenadas y SHA-256 de los bytes de cada archivo. El coordinador cotejó el índice con las 48 huellas antes del commit.

## Revisiones independientes

Dos agentes distintos completaron la revisión de código y la de seguridad sobre la misma huella final. Una pasada intermedia se interrumpió por el límite de uso. Se corrigió su hallazgo y se repitieron ambas revisiones.

| Revisión | Hallazgo | Corrección y comprobación | Estado |
| --- | --- | --- | --- |
| Código | CODE-001, media. Un resultado anterior sustituía la IP que acababa de devolver el catálogo. | La tabla muestra el contenido del catálogo. La comprobación simulada conserva la IP recién recibida aunque el último resultado indique otra. | Corregido. |
| Código | CODE-002, baja. Tras un fallo inicial, una recuperación sin zonas dejaba el aviso de error del catálogo. | La primera respuesta válida inicializa el catálogo. Firefox y Node verificaron la recuperación tras 503 sin zonas. | Corregido. |
| Código | CODE-003, media. Revalidar la credencial durante el ciclo manual podía descartar su resultado. | La comprobación distingue el nonce de la versión de metadatos. SQLite actualiza la versión del resultado en la misma transacción al revalidar. `TestManualSyncSurvivesCredentialMetadataRevalidation` retiene la lectura, revalida y verifica la escritura y la conservación del resultado. | Corregido. |
| Código | CODE-004, baja. Una lectura de catálogo en curso podía ocultar la actualización de la IP. | Una escritura confirmada invalida la lectura previa de la zona visible y vuelve a pedir la página. La regresión simulada entrega la respuesta antigua al final y comprueba que no reemplaza el dato fresco. | Corregido. |
| Seguridad | SEC-001, media. El mismo ID podía apuntar a un nombre distinto al que mostraba la fila al seleccionar el registro. | El panel envía `expected_name`. El servidor lo compara con el detalle remoto y devuelve 409 si difiere. La prueba confirma que el destino y su revisión permanecen intactos. | Corregido. |

**Veredicto final de código** Sin fallos detectados. Pasaron la suite Go, `go vet`, las regresiones focalizadas, la sintaxis JavaScript, las pruebas del generador y la comparación exacta del HTML derivado.

**Veredicto final de seguridad** Sin fallos detectados. Se revisaron autenticación y origen, entradas, protección de credenciales, destinos HTTP, persistencia, comprobaciones previas al PATCH y artefactos. Pasaron las pruebas Go de web, Cloudflare, SQLite y worker, la sintaxis JavaScript, las regresiones simuladas del panel y la comprobación del diff preparado.

## Comprobaciones del coordinador

- Compilación de Tailwind, `go test ./...`, `go vet ./...`, `go test -race ./...`, sintaxis JavaScript, pruebas Node del generador y `git diff --cached --check` con salida 0.
- Cobertura global **89,18 %** (1.072 de 1.202 sentencias) con el mínimo del 80 %.
- Firefox, servidor local temporal y catálogo simulado. Verificó la recuperación sin zonas, prioridad del catálogo fresco, un refresco por escritura y envío del nombre mostrado. Node verificó también la respuesta tardía.

## Límites

Las llamadas y escrituras DNS se comprobaron con respuestas simuladas. El bloqueo local coordina cambios hechos en IpSyncer. Cloudflare puede recibir cambios externos entre la lectura del registro y el PATCH. No se realizó una auditoría actualizada de CVEs. No quedaron defectos pendientes ni riesgos aceptados por excepción.
