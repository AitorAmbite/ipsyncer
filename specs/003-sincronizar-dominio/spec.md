# Especificación de la funcionalidad — Sincronización de un dominio

**Rama** `t3/levantar-servicio`

**Creada** 2026-12-06

**Estado** Borrador

**Petición** Elegir qué dominio actualizar y ejecutar la sincronización con un intervalo guardado en la base de datos. Relanzar el worker cuando se cambie ese intervalo en Ajustes.

## Escenarios de usuario y pruebas

### Historia 1. Elegir el registro del dominio (P1)

Como administrador de IpSyncer, quiero indicar qué nombre de dominio debe seguir mi IP pública para limitar las actualizaciones al registro que he elegido.

**Prueba independiente.** Con una integración de Cloudflare guardada y una zona accesible, seleccionar un registro A desde Registros DNS y recargar la página para comprobar que la selección se conserva.

1. Dada una zona seleccionada en Cloudflare con registros A existentes, cuando el administrador marca uno para vigilar, el panel muestra el nombre completo y su zona como destino activo.
2. Dado un destino activo, cuando el administrador selecciona otro registro o quita la selección, el primer registro deja de estar vigilado. Si la nueva selección no se guarda, se conserva la anterior.
3. Dada una zona que no está incluida en la integración guardada o un registro que ya no existe, la aplicación impide seleccionarlo como destino.

### Historia 2. Sincronizar la IP pública (P1)

Como administrador, quiero que IpSyncer actualice el registro elegido si cambia mi IP pública, aunque el panel esté cerrado.

**Prueba independiente.** Con un registro vigilado y un intervalo guardado, iniciar IpSyncer y observar un ciclo con la misma IP y otro con una IP distinta.

1. Dada una configuración válida, al iniciar IpSyncer el worker carga el intervalo guardado y realiza la primera comprobación. Las comprobaciones posteriores respetan ese intervalo.
2. Si la IPv4 pública es distinta del valor del registro, el worker actualiza el contenido del registro elegido y registra el resultado. Si coincide, registra la comprobación sin enviar una escritura a Cloudflare.
3. Si no puede obtener una IPv4 válida, el registro ha desaparecido o Cloudflare rechaza la actualización, el panel muestra el problema. Un fallo de comprobación no detiene la programación de ciclos posteriores.
4. Si todavía no hay un destino o falta la integración de Cloudflare, el worker queda en espera y el panel indica qué falta. Al guardar un destino válido, empieza la primera comprobación.
5. Con un destino válido, el administrador puede pulsar **Sincronizar ahora** para adelantar la comprobación. Si hay un ciclo en curso, la solicitud queda en cola. El panel muestra el progreso y el resultado real de la comprobación.

### Historia 3. Cambiar el intervalo desde Ajustes (P1)

Como administrador, quiero cambiar cada cuánto se ejecuta la sincronización desde Ajustes y que el cambio se aplique con IpSyncer en marcha.

**Prueba independiente.** Cambiar el intervalo durante una espera y durante una comprobación en curso. Confirmar que se aplica el nuevo intervalo, que solo hay un ciclo activo y que el ajuste se conserva al reiniciar IpSyncer.

1. Dado un worker en espera, cuando se guarda un intervalo distinto, el worker se relanza con ese valor y descarta la espera anterior. El nuevo ciclo puede empezar en cuanto el worker esté disponible.
2. Si hay una comprobación en curso, el nuevo ciclo empieza cuando la anterior termina. Si se guardan varios intervalos mientras tanto, se aplica el último valor guardado.
3. Si el valor introducido no es un número entero positivo de minutos o el guardado falla, Ajustes muestra el error y conserva la configuración y la programación activas.
4. Si se guarda otra vez el mismo valor, se conserva la programación vigente. Al reiniciar IpSyncer se recupera el último valor guardado.
5. Si es el primer arranque y todavía no hay un intervalo guardado, Ajustes muestra cinco minutos y el worker usa ese valor.

### Casos límite

- Sin una sesión de administrador, los cambios de destino e intervalo se rechazan y la configuración persiste como estaba.
- Dos zonas pueden contener registros con el mismo nombre. La selección conserva la identidad del registro y de su zona para actualizar el destino correcto.
- Si se cambia, retira o pierde el destino, el worker deja de iniciar escrituras para el destino anterior. Una escritura que Cloudflare ya recibió puede terminar. Las comprobaciones siguientes solo usan el destino vigente.
- Una comprobación que dura más que el intervalo termina antes de que arranque la siguiente. Las ejecuciones omitidas no se acumulan.
- Si la integración se guardó con una advertencia sobre DNS Edit, la aplicación mantiene esa distinción hasta que Cloudflare acepte o rechace una actualización real. Una comprobación con IP coincidente no demuestra permiso de escritura.

## Requisitos

### Requisitos funcionales

- **FR-001.** Solo el administrador autenticado puede seleccionar o quitar el destino y cambiar el intervalo. En Registros DNS puede ver y marcar un único registro A existente perteneciente a las zonas seleccionadas en su integración de Cloudflare.
- **FR-002.** Guardar de forma persistente el identificador de zona, el identificador de registro y el nombre completo del destino. Si el registro desaparece o su zona deja de estar seleccionada, informar del problema y esperar una selección válida. No sustituirlo automáticamente por otro registro del mismo nombre.
- **FR-003.** Mostrar en Ajustes el intervalo de comprobación en minutos enteros positivos. Guardar este valor en la tabla de configuraciones de la base de datos. Si todavía no hay un valor guardado, usar cinco minutos y mostrar ese valor en Ajustes.
- **FR-004.** Al iniciar IpSyncer, el worker debe leer el intervalo y recuperar el destino guardado. Con una configuración válida, debe realizar una primera comprobación al activarse y esperar el intervalo configurado entre el fin de un ciclo y el comienzo del siguiente. Sin un destino válido, debe quedar en espera.
- **FR-005.** Guardar un intervalo distinto en Ajustes debe relanzar el worker con el nuevo valor dentro de la misma ejecución de IpSyncer. El relanzamiento invalida la espera anterior y da paso a una primera comprobación tan pronto como el worker quede libre. Los cambios rechazados y los guardados sin cambio de valor no alteran la programación.
- **FR-006.** Solo puede haber una comprobación de sincronización activa a la vez. Ante guardados concurrentes o sucesivos, rige el último valor confirmado. Ninguna comprobación posterior puede usar el intervalo sustituido.
- **FR-007.** En cada ciclo, obtener la IPv4 pública y el valor actual del registro elegido. Actualizar solo el contenido de ese registro cuando los dos valores sean distintos. Preservar el resto de sus campos, incluidos nombre, TTL y proxy. La sincronización no crea ni elimina registros.
- **FR-008.** Si falla la detección de IP, la lectura del destino o la actualización, informar del resultado real y conservar la programación para el siguiente ciclo, salvo que falte un destino válido. Una escritura rechazada no cuenta como sincronización satisfactoria.
- **FR-009.** Mostrar en el panel el destino vigente, la última comprobación y su resultado, distinguiendo espera, sin cambios, actualización y error. El estado debe reflejar comprobaciones reales y preservar la distinción entre lectura del DNS y permiso de escritura. Los mensajes no incluyen credenciales.
- **FR-010.** Permitir al administrador solicitar una comprobación inmediata del destino vigilado desde Registros DNS. La solicitud se vincula al destino y a la revisión que muestra el panel. El worker procesa como máximo una solicitud manual pendiente, sin solapar ciclos ni escribir si la IPv4 coincide. El intervalo guardado sigue vigente y se cuenta desde la finalización de la comprobación.

### Entidades

- **Destino vigilado.** Identidad de zona y registro dentro de la integración guardada, y nombre completo que identifica el destino ante el administrador.
- **Configuración de sincronización.** Intervalo vigente en minutos y destino seleccionado, cuando existe.
- **Resultado de comprobación.** Fecha y hora del ciclo, destino, IPv4 observada cuando se pudo obtener y resultado de la comprobación o actualización.

## Criterios de éxito

### Resultados medibles

- **SC-001.** Tras recargar el panel y reiniciar IpSyncer, el destino seleccionado y el intervalo guardado coinciden con los últimos valores confirmados.
- **SC-002.** En un ciclo con IPv4 distinta y Cloudflare disponible, se actualiza un solo registro, el elegido. Con IPv4 coincidente o inválida, se envían cero escrituras.
- **SC-003.** Un intervalo cambiado se aplica en el primer ciclo que pueda empezar tras guardarlo. En una prueba con tres cambios consecutivos durante un ciclo, la programación posterior usa el último valor y se observa un máximo de un ciclo activo en cualquier momento.
- **SC-004.** Ante un fallo de lectura o escritura, el panel muestra el error al consultar el resultado de ese ciclo. El siguiente ciclo se ejecuta con el intervalo vigente si el destino sigue siendo válido.

## Supuestos

- El dominio puede ser el nombre raíz de la zona o un subdominio. Para esta primera versión se vigila un solo registro A existente y se sincroniza IPv4. La creación de registros, los registros AAAA y la vigilancia de varios registros quedan fuera del alcance.
- Se reutilizan la cuenta de administrador, el panel de Registros DNS y la integración de Cloudflare. Ajustes es el lugar donde se configura la frecuencia.
- Se toma un intervalo inicial de cinco minutos. Al arrancar con un destino válido o al relanzar el worker, la primera comprobación comienza sin esperar ese intervalo. Cuando se guarda por primera vez un destino válido, el worker sale de espera.
