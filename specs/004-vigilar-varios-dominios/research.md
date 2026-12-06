# Investigación — Vigilancia múltiple

**Fecha**: 2026-12-06. Evidencia: código del repositorio; no se requieren consultas externas ni cambios de versiones.

## 1. Colección y migración única

**Decisión**: nueva tabla de destinos y resultados por identidad local monotónica; registrar la aplicación de la migración 004 en la transacción de arranque.

**Motivo**: `internal/store/migrations/003_sync.sql` limita configuración y resultado a `id=1`; `internal/store/sqlite.go` ejecuta todos los scripts actuales al abrir la base. Un simple INSERT desde el destino heredado en cada apertura lo restauraría tras una baja.

**Alternativas**: una lista JSON dificulta operaciones independientes; repetir una copia idempotente por pareja zona-registro no impide restaurar una fila eliminada. Reconstruir toda la configuración aporta riesgo sin beneficio para este alcance.

## 2. Concurrencia y generaciones

**Decisión**: revisión de colección para altas y generación por destino para bajas, resultados y sincronización manual. La generación no se reutiliza después de eliminar. Comprobar la revisión de integración al confirmar un alta validada remotamente.

**Motivo**: `SetTarget` valida en red antes de adquirir el gate; `SaveSyncTarget` usa una revisión global de destino. Con múltiples registros, no puede invalidarse el trabajo de todos cada vez que cambia uno, ni aceptarse una operación antigua tras retirar y recrear el mismo registro.

**Alternativas**: reemplazar la lista completa pierde cambios de otras pestañas; usar solo la pareja de IDs permite confundir selecciones de distintas generaciones. Conflictos de alta se muestran al usuario para recargar, sin reintento automático.

## 3. Un bucle y un timeout por destino

**Decisión**: conservar `Run`, extraer detección de IP al nivel de ciclo y recorrer secuencialmente con timeout por registro. No paralelizar.

**Motivo**: `check.go` obtiene IP y da 25 segundos al único destino; `worker.go` controla un solo bucle. Reutilizar ese presupuesto para toda una lista puede impedir atender los últimos registros. El timeout por registro mantiene acotada cada operación sin inventar un máximo de producto.

**Alternativas**: worker por dominio y concurrencia limitada complican la seguridad de cambios, cancelación y rate limiting sin evidencia de necesidad. La duración de un ciclo crecerá con el número de destinos y la latencia del proveedor; el siguiente intervalo comienza al terminar.

## 4. Gate y credenciales

**Decisión**: conservar el gate de `Service` alrededor de revalidación local y escritura remota, compartido con bajas y `SaveCloudflare`, pero liberarlo entre registros. Usar identidad de credencial (nonce) y versión de integración de forma equivalente al código actual.

**Motivo**: `updateRecord` ya evita escrituras con una selección o credencial sustituida. `cloudflare.go` invalida hoy el único destino cuando sale de alcance y arrastra resultados al revalidar. Ambas operaciones deben aplicarse por destino y conservar la distinción entre cambio real de credencial y revalidación diagnóstica.

**Alternativas**: bloquear todo el ciclo retrasaría innecesariamente cambios; comprobar antes de adquirir el gate dejaría una carrera entre baja y escritura.

## 5. Resultados y contratos

**Decisión**: separar listado de vigilancia del catálogo DNS paginado y representar resultados por destino con ciclo, generación y versión de integración. Mantener solo el último resultado, con un identificador de ciclo persistente monotónico para distinguir ejecuciones.

**Motivo**: `dashboard_data.go` fija `watched_count=1` y expone `target`/`sync` únicos; `web/static/dashboard.js` usa ese par global. El filtro por zona no debe esconder dominios que requieran atención ni mezclar un resultado anterior con el ciclo actual.

**Alternativas**: duplicar estado en cada página del catálogo pierde visibilidad de otras zonas; un historial completo es una ampliación no solicitada.

## 6. Compatibilidad y alcance

**Decisión**: nuevos endpoints explícitos para añadir y retirar; rechazar el endpoint antiguo de reemplazo. Conservar `/api/dashboard/sync` con identidad y generación individual, actualizar UI y pruebas a la vez. Intervalo y autenticación no cambian.

**Motivo**: traducir `target:null` a retirar todos sería destructivo y contrario a las bajas individuales. La compatibilidad requerida es conservar configuración y comportamiento de un destino, no perpetuar un contrato que reemplaza la colección.

**Alternativas**: una capa de reemplazo compatible reintroduce pérdidas de selección. No hay nuevas dependencias ni incógnitas bloqueantes.
