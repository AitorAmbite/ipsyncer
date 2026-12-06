# Revisiones previas a PR — Cloudflare y HTML de tareas

## Referencias y alcance final

- Destino: `main`, confirmado como rama predeterminada del repositorio en GitHub. La comparación con la base revisada en GitHub devolvió `identical` antes de publicar la rama.
- Base (merge-base origin/main HEAD): `9158b55b4a4af05c5dbbd91604266857aba351f3`.
- HEAD revisado: `9158b55b4a4af05c5dbbd91604266857aba351f3`, rama `t3/cloudflare-token-permissions-spec`.
- Diff revisado: desde esa base a HEAD más contenido preparado, sin preparar y todos los nuevos no ignorados. No había cambios preparados. Son 40 archivos: implementación Cloudflare, pruebas, configuración Docker/entorno, generador HTML y hook, páginas derivadas y documentos Spec Kit. Se excluye únicamente este informe de la revisión recursiva.
- Identidad del contenido local: SHA-256 `1beb63d0d3dc1c2126bad3c392b688c18c46a20f979c559a62c9af494864a844`. Se calcula sobre JSON UTF-8 de lista ordenada de objetos con claves ordenadas `path` y `sha256` del contenido final de cada archivo (o `deleted`), usando separadores JSON estándar de Python. El SHA de HEAD por sí solo no identifica estos cambios sin commit.

## Revisiones independientes

Dos agentes distintos hicieron una primera revisión y repitieron ambas revisiones completas sobre el contenido final después de las correcciones. No se editaron archivos durante las revisiones finales.

| Agente | Hallazgo | Corrección y verificación | Estado |
| --- | --- | --- | --- |
| review_code_final | CODE-001, media: cambiar de token de cuenta a usuario conservaba y enviaba account_id oculto, provocando rechazo. | Limpiar ID al cambiar y enviar cuenta vacía para user. Regresión Chromium cambia cuenta → usuario, descubre y guarda. | Corregido; revisión final sin fallos detectados. |
| review_code_final | CODE-002, baja: errores de persistencia devolvían configuration_unavailable en vez del unavailable documentado. | Diferenciar ErrProtection de persistencia y alinear pruebas. Casos de tabla ausente y trigger que impide escritura verifican error sanitizado. | Corregido; revisión final sin fallos detectados. |
| review_security_final | SEC-001, media: generador podía seguir enlace simbólico de salida y sobrescribir otro archivo accesible. | lstat, rechazo de salida no regular, O_NOFOLLOW/fstat al leer, temporal exclusivo y rename atómico; no seguir directorios simbólicos. Prueba conserva centinela y comprueba idempotencia. | Corregido; revisión final sin fallos detectados. |

No hay defectos pendientes ni riesgos aceptados por excepción. No se emitieron sugerencias opcionales bloqueantes.

## Comprobaciones ejecutadas

- Revisor de código: `go test ./...`, pruebas Node del generador, sintaxis JS, diff --check y comparación en memoria de HTML derivados: correctos.
- Revisor de seguridad: pruebas Go de Cloudflare/store/config/web, pruebas Node del generador y diff --check: correctos.
- Coordinador, después de correcciones: suite global con puerta de cobertura **89.92 % (642/714 sentencias)**, mínimo 80 %, salida 0; `go vet ./...`, diff --check y generación HTML: correctos.
- Coordinador, Chromium: cambio cuenta → usuario, 30 zonas, campo limpio, guardado con advertencia, revalidación y timeout recuperable: correcto, usando respuestas simuladas.
- El detector de carreras se ejecutó en la fase anterior y no se repitió sobre estas correcciones. No se atribuye esa comprobación al contenido final.

## Límites

No se hicieron llamadas autenticadas reales a Cloudflare ni mutaciones DNS. No se realizó una auditoría actualizada de CVEs. Chromium y Go usaron herramientas/cachés temporales del entorno. Las revisiones no garantizan ausencia de todos los defectos. La automatización del HTML sigue limitada al hook de Claude y al comando explícito, tal como declara README; no existe hook de Codex instalado.

Esta puerta es una instrucción operativa para agentes, no una protección de GitHub o check de CI. La huella de contenido vincula estas revisiones a los archivos aprobados. Cualquier cambio en esos archivos requiere repetir ambas revisiones.
