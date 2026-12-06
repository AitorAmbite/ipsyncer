# Investigación — Sincronización de un dominio

Investigación documental del 2026-12-06. Se revisó el código existente y la documentación de los proveedores.

## Programación y concurrencia

**Decisión.** Un solo worker ligado al proceso y un temporizador de un disparo desde el final del ciclo. Un aviso tras la confirmación de cambios descarta la espera activa. La revisión en SQLite distingue un aviso duplicado de dos cambios efectivos que devuelven un campo al valor inicial. El ciclo empieza al cargar la configuración vigente, después de reunir los avisos pendientes. Un guardado que se confirma después de esa carga se aplica en el siguiente ciclo. Si no puede empezarse una comprobación por falta de un destino válido, el worker conserva la causa y espera un cambio.

**Motivo.** La frecuencia se aplica sin reiniciar el servidor ni replicar configuración en memoria. Una sola goroutine evita acumular comprobaciones o ejecutarlas en paralelo.

**Alternativas.** Un ticker fijo podría acumular vencimientos durante comprobaciones lentas. Lanzar una goroutine por cada guardado obliga a coordinar el cierre del worker anterior. Un proceso separado necesitaría otro mecanismo para comunicar cambios y garantizar exclusión.

## Destino y Cloudflare

**Decisión.** Listar una página de registros A por zona seleccionada y verificar la selección mediante la identidad de zona y registro. En cada ciclo obtener el registro por esos identificadores. Si cambia la IPv4, enviar un PATCH con `content` como único campo. Reutilizar la versión de Cloudflare y el cifrado existentes. Para los cambios de destino, la sustitución de credencial o alcance y la revalidación que cambia sus metadatos, compartir una exclusión con la comprobación final y el PATCH. Las lecturas previas y el guardado de frecuencia quedan fuera de esa exclusión.

**Motivo.** El ID evita confundir nombres duplicados. PATCH conserva los demás campos configurados. La exclusión cierra el intervalo entre la lectura de la configuración vigente y el envío de la escritura. El plazo del ciclo limita la espera y SQLite no mantiene una transacción abierta durante el HTTP.

**Alternativas.** Un PUT con una copia del registro puede sobrescribir cambios externos. Buscar por nombre podría elegir otro registro tras un borrado o en otra zona. Releer la configuración justo antes del PATCH, sin coordinar la confirmación de cambios, deja una carrera entre la lectura y el envío.

Cloudflare admite paginación del listado y actualización parcial por ID. El listado y el detalle admiten lectura. Un PATCH aceptado comprueba permiso efectivo para esa operación y destino en ese momento. La evidencia del ciclo se conserva separada de la validación del token. Un resultado ambiguo, como un timeout de escritura, se presenta como error de confirmación. El siguiente ciclo compara el estado real antes de decidir si corresponde escribir. [Listado](https://developers.cloudflare.com/api/go/resources/dns/subresources/records/methods/list/) · [Detalle](https://developers.cloudflare.com/api/go/resources/dns/subresources/records/methods/get/) · [Actualización](https://developers.cloudflare.com/api/resources/dns/subresources/records/methods/edit/) · [Guía de actualización de registros](https://developers.cloudflare.com/dns/manage-dns-records/how-to/create-dns-records/)

## IPv4 pública

**Decisión.** Consultar por HTTPS el endpoint IPv4 en texto plano de ipify desde el worker. Usar un cliente sin credenciales ni redirecciones, con plazo y cuerpo acotados. Parsear una única IPv4 pública y rechazar IPv6, direcciones locales, privadas o de rangos especiales que no son globalmente alcanzables. Las pruebas sustituyen el transporte. No introducir un selector de proveedores en Ajustes.

**Motivo.** La comprobación necesita la IP de salida del servidor donde se ejecuta IpSyncer, que puede estar detrás de NAT. La dirección del navegador no representa necesariamente ese servidor. [API de ipify](https://www.ipify.org/)

**Alternativas.** Obtener solo la dirección de la interfaz local devuelve una IP privada en muchas instalaciones. Consultar desde el navegador actualiza el registro con la salida del cliente. Varios proveedores añadirían lógica de elección y fallo que esta versión no necesita.

## Estado y errores

**Decisión.** Mantener el estado de sincronización separado del listado remoto y persistir solo el último resultado del destino actual. No conservar históricos. Los errores transitorios se muestran y se vuelve a intentar en el ciclo siguiente. Un registro confirmado como inexistente o fuera del alcance queda en espera hasta que se seleccione un destino válido. Un rechazo de escritura no se convierte en éxito ni en diagnóstico de un permiso concreto sin evidencia suficiente.

**Motivo.** Una caída de Cloudflare no debe ocultar la selección y el resultado ya guardados. La paginación acota cada lectura y evita que el panel recorra todas las zonas. Si el proveedor impone una espera, el worker conserva la frecuencia configurada y evita llamadas a Cloudflare mientras esté vigente esa espera. [Límites de la API de Cloudflare](https://developers.cloudflare.com/fundamentals/api/reference/limits/)
