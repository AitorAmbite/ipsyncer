# Plan de implementación — Sincronización de un dominio

**Rama Git** `t3/levantar-servicio` · **Fecha** 2026-12-06 · **Especificación** [spec.md](spec.md)

## Resumen

El panel permitirá elegir un único registro A de una zona de Cloudflare ya configurada. Un worker de IpSyncer leerá el destino y el intervalo de SQLite, consultará la IPv4 pública y actualizará únicamente el contenido del registro si ha cambiado. Guardar otro intervalo en Ajustes despertará al mismo worker, que empezará el nuevo ciclo cuando esté libre.

## Contexto técnico

| Aspecto | Diseño |
| --- | --- |
| Lenguaje y web | Go 1.26 según `go.mod`, Gin, HTML con plantillas y JavaScript servido desde el binario, Tailwind CSS v4. |
| Persistencia | SQLite con `database/sql` y el driver existente. Migración aditiva e idempotente para configuración, destino y último resultado. |
| Proveedores | ipify para IPv4 pública desde el proceso de IpSyncer. Cliente HTTP de Cloudflare existente para listar, leer y actualizar registros. |
| Ejecución | Un binario, una instancia sobre el volumen SQLite y un worker. Arranque y apagado en `cmd/ipsyncer/run`. |
| Presupuesto | Cada ciclo dispone de un plazo total de 25 segundos. El temporizador espera el intervalo después de cada ciclo. Las lecturas desde el panel solicitan una página de una zona por petición. |
| Pruebas | Go con SQLite temporal y transportes HTTP controlados. Temporizador controlado en las pruebas del worker. Verificar el panel con datos de prueba y ejecutar los controles de compilación y cobertura existentes. |

## Verificación de la constitución

Antes del diseño, el alcance cumple el stack, conserva el contrato de Cloudflare y deja en una sola fuente de verdad la configuración. Después del diseño, una goroutine y un temporizador cubren la necesidad sin procesos auxiliares ni nuevas dependencias de paquetes. Se reutilizan el cliente saliente, el cifrado, la sesión, los errores JSON y el diseño del panel. Una exclusión breve entre el comienzo de la escritura DNS y la confirmación de cambios de destino evita que una comprobación anterior escriba tras un cambio confirmado. La revisión de código y la de seguridad siguen siendo obligatorias antes de una eventual PR.

## Estructura del proyecto

| Ruta | Responsabilidad |
| --- | --- |
| `cmd/ipsyncer/main.go` | Construir el servicio, iniciar un worker tras abrir SQLite y obtener el listener, y esperar al worker antes de cerrar SQLite. |
| `internal/store/` | Migración aditiva y operaciones de configuración, destino y resultado. |
| `internal/cloudflare/` | Cliente de listado, detalle y actualización parcial de registros. Mantener el comportamiento de incorporación del token. |
| `internal/syncer/` | Detección de IPv4, ciclo periódico y coordinación de configuración. Exponer a la web las operaciones que necesitan compartir esa coordinación. |
| `internal/web/` y `web/` | Rutas y controles de Registros DNS y Ajustes, navegación y estado real del ciclo. |
| `README.md` | Documentar el worker, el origen de la IPv4, el intervalo y su validación local o en Docker. |

## Secuencia de implementación

1. Añadir la migración y el acceso a datos. Cubrir una base nueva y una base con la configuración de Cloudflare previa. Sembrar el intervalo inicial de cinco minutos sin sobrescribir preferencias.
2. Extender el cliente de Cloudflare. Listar registros A por zona con paginación, leer y comprobar el registro por ID y actualizar exclusivamente `content` mediante PATCH. Añadir la consulta independiente de IPv4. Comprobar respuestas incompletas, errores y plazos con transporte simulado.
3. Ejecutar el worker con un temporizador de un disparo y un aviso de capacidad uno. Cargar SQLite al arrancar, al despertar y antes de iniciar otro ciclo. Al cambiar el intervalo, el destino o la integración, el guardado confirma primero la transacción y publica después un aviso sin transportar valores. El worker carga el último valor confirmado y descarta avisos duplicados con la revisión guardada.
4. Vincular el worker al ciclo de vida HTTP. Durante una comprobación resolver la IPv4 y leer el DNS fuera de la exclusión de escrituras. Antes de enviar el PATCH, comprobar bajo esa exclusión que siguen vigentes la revisión del destino, la credencial de Cloudflare y su alcance. La revalidación de metadatos conserva el resultado asociado a esa credencial. La exclusión respeta el plazo de la operación. Los cambios de intervalo pueden confirmarse durante esa escritura. El apagado cancela solicitudes y espera al worker antes de cerrar SQLite.
5. Conectar Registros DNS y Ajustes al mismo servicio. La selección solo acepta registros comprobados en zonas guardadas cuyo nombre coincide con el que vio el usuario. Mostrar destino, opción de quitarlo, intervalo y resultado real. El resumen local se consulta sin contactar con Cloudflare. Tras una nueva escritura confirmada se refresca la página del catálogo que muestra el destino.
6. Verificar los cuatro criterios de éxito, la compatibilidad HTTP, la paginación, la ausencia de secretos en errores, el guardado concurrente y el cierre. Documentar la evidencia obtenida y los escenarios externos que queden por ejecutar.

## Comprobación manual

El botón **Sincronizar ahora** envía la identidad y revisión del destino mostrado. El servidor aplica sesión y origen y rechaza una revisión obsoleta. El worker mantiene como máximo una solicitud manual pendiente en memoria, vinculada a esa revisión. La comprobación manual usa el mismo ciclo periódico y arma la siguiente espera al terminar. El panel consulta el estado de la solicitud y el último resultado en el resumen local.

## Artefactos de diseño

- [Investigación y decisiones](research.md)
- [Modelo de datos y estados](data-model.md)
- [Contratos HTTP y de proveedores](contracts/http.md)
- [Guía de validación](quickstart.md)
