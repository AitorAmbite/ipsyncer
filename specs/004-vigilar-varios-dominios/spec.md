# Especificación de la funcionalidad — Vigilar varios dominios

**Rama**: `t3/multi-domain-monitoring`

**Creada**: 2026-12-06

**Estado**: Borrador validado para planificación

**Petición**: «Tenemos que permitir vigilar varios dominios a la vez. Crea spec».

## Escenarios de usuario y pruebas

### Historia 1. Mantener varios dominios vigilados (P1)

Como administrador, quiero añadir varios dominios a la vigilancia sin que cada selección sustituya a la anterior, para mantenerlos asociados a mi IP pública.

**Prueba independiente.** Añadir tres registros A de dos zonas autorizadas, recargar el panel y reiniciar IpSyncer; comprobar que los tres siguen seleccionados. Retirar uno y comprobar que los otros dos permanecen.

1. Dado un registro vigilado, cuando se añade otro registro A válido, ambos quedan vigilados y visibles como tales.
2. Dadas varias zonas seleccionadas en la integración, cuando se añaden registros de distintas zonas, se conserva la identidad y zona de cada uno.
3. Dado un registro ya vigilado, cuando se vuelve a añadir, no se duplica ni se borra su estado.
4. Dados varios registros vigilados, cuando se retira uno, solo ese registro deja de vigilarse. Si falla el guardado, se conserva la selección confirmada.
5. Dada una instalación con un destino único guardado, cuando se habilita esta funcionalidad, ese destino permanece vigilado sin tener que seleccionarlo otra vez y se conserva el intervalo.

### Historia 2. Sincronizar todos los dominios (P1)

Como administrador, quiero que todos los registros vigilados sigan la IPv4 pública del servidor aunque el panel esté cerrado.

**Prueba independiente.** Vigilar tres registros: uno con IP coincidente, otro con IP distinta y otro que rechace la actualización. Ejecutar un ciclo y comprobar que el primero no recibe escritura, el segundo se actualiza y el tercero muestra su error.

1. Dados varios registros vigilados, al activarse la sincronización se obtiene una IPv4 pública común al ciclo y se comprueba cada registro elegible.
2. Si el contenido de un registro coincide, no se escribe. Si difiere, solo se modifica su contenido y se preservan los demás campos.
3. Si falla un registro, los demás se siguen comprobando y cada uno conserva su propio resultado.
4. Si falla la obtención de una IPv4 válida, no se escribe en ningún registro y se informa del fallo común sin presentar resultados satisfactorios para ese ciclo.
5. Si se retira un registro durante un ciclo, no se inician nuevas escrituras para él tras confirmar la retirada. Una escritura ya enviada puede terminar; los demás registros continúan.

### Historia 3. Consultar resultados y adelantar una sincronización (P2)

Como administrador, quiero identificar qué dominios están actualizados o tienen problemas y solicitar una comprobación inmediata de uno concreto.

**Prueba independiente.** Con dos registros vigilados, consultar sus resultados y solicitar la sincronización manual de uno; verificar que la solicitud no se aplica al otro ni a una selección obsoleta.

1. Dados varios destinos, el panel muestra el nombre y la zona, la última comprobación y el resultado individual, distinguiendo espera, sin cambios, actualización y error.
2. Dado un resultado mixto, el resumen distingue cuántos registros están vigilados, cuántos se comprobaron correctamente y cuántos fallaron; no presenta un éxito global completo.
3. Dado un registro vigilado, al pulsar **Sincronizar ahora** se comprueba ese registro sin quitar ni sustituir los demás, y el panel muestra su progreso y resultado real.
4. Si el destino de una solicitud manual ya no está vigilado o ha cambiado de identidad, se rechaza la solicitud obsoleta sin actuar sobre otro destino.

### Casos límite

- Cero destinos: la sincronización queda en espera; retirar el último no elimina el intervalo.
- Un solo destino: se conserva el comportamiento de sincronización existente.
- Registros con el mismo nombre en zonas distintas: se identifican y operan por separado.
- Registro eliminado, renombrado, de tipo distinto a A o zona retirada de la integración: se muestra como no disponible, no se sustituye por otro del mismo nombre y no bloquea los demás destinos válidos.
- Integración ausente o inaccesible: se informa del bloqueo común y no se envían escrituras; se mantienen las selecciones para poder recuperarlas o retirarlas.
- Ciclo más largo que el intervalo o petición manual durante un ciclo: no hay ciclos solapados ni acumulación de ejecuciones periódicas atrasadas.
- Altas y bajas desde paneles desactualizados: una operación sobre un registro no reemplaza la colección ni deshace cambios confirmados en otros registros.
- Fallo al añadir un destino: no altera los destinos previamente confirmados.
- Sesión ausente o petición no autorizada: se rechaza cualquier cambio o solicitud manual sin modificar la configuración.

## Requisitos

### Requisitos funcionales

- **FR-001.** Permitir al administrador autenticado añadir y retirar individualmente registros A existentes de cualquiera de las zonas seleccionadas en la integración de Cloudflare. Añadir uno no sustituye a los demás.
- **FR-002.** Guardar persistentemente una colección sin duplicados, identificando cada destino por su zona y registro y conservando su nombre completo. La misma pareja zona-registro solo puede aparecer una vez.
- **FR-003.** Conservar el destino único y el intervalo existentes al introducir la colección; recuperar todos los destinos confirmados tras recargar el panel y reiniciar IpSyncer.
- **FR-004.** Validar que cada alta corresponde a un registro A existente en una zona autorizada. Un rechazo o fallo de guardado deja intacta la colección confirmada. Retirar un destino no requiere que Cloudflare esté disponible.
- **FR-005.** Aplicar a todos los destinos el intervalo global existente, inicialmente cinco minutos si no hay valor guardado. Mantener su cambio desde Ajustes, el reinicio de la espera al cambiarlo y un máximo de un ciclo activo. El intervalo se cuenta desde la finalización del ciclo.
- **FR-006.** En cada ciclo periódico, obtener una única IPv4 pública válida y comprobar todos los destinos elegibles al comenzar el ciclo que sigan vigentes al actuar sobre ellos. Un destino añadido durante el ciclo se comprueba en el siguiente ciclo; si no había ninguno, el alta activa la primera comprobación sin esperar el intervalo.
- **FR-007.** Actualizar únicamente el contenido de los registros cuya IPv4 difiera, preservando nombre, TTL, proxy y demás campos. No crear ni eliminar registros DNS y no modificar registros ajenos a la vigilancia vigente.
- **FR-008.** Aislar los fallos de lectura, disponibilidad o escritura por destino: continuar con los demás, registrar el resultado individual y mantener los ciclos posteriores. Un fallo común de detección de IP impide todas las escrituras de ese ciclo.
- **FR-009.** Antes de iniciar una escritura, verificar que el destino sigue vigilado y pertenece a una zona permitida de la integración vigente. Una retirada confirmada impide nuevas escrituras para ese destino; no cancela escrituras ya enviadas.
- **FR-010.** Mostrar los destinos vigilados y sus resultados individuales en el panel, incluso si pertenecen a distintas zonas. Identificar cuándo se comprobó cada uno y distinguir resultados anteriores de la ejecución actual. Los totales deben corresponder a la colección y a resultados reales, sin contar destinos pendientes como sincronizados.
- **FR-011.** Mantener **Sincronizar ahora** por registro vigilado, vinculando la solicitud a la identidad y selección vigentes que muestra el panel. Procesarla sin solapar ciclos, con como máximo una solicitud manual pendiente en total; si está ocupada por otro destino, informar sin reemplazarla silenciosamente. Las solicitudes repetidas del mismo destino se agrupan.
- **FR-012.** No sustituir automáticamente un destino desaparecido o renombrado por otro. Mostrar su indisponibilidad y permitir retirarlo o volver a seleccionar explícitamente un destino válido, conservando el resto de la vigilancia.
- **FR-013.** Las operaciones concurrentes deben preservar los cambios confirmados sobre otros destinos. Una petición obsoleta no puede restaurar una selección retirada ni sobrescribir toda la colección.
- **FR-014.** Mantener la distinción existente entre validación de lectura y permiso de edición: una coincidencia de IP no demuestra escritura y una actualización rechazada no cuenta como éxito. No mostrar credenciales en estados ni errores.

### Entidades

- **Destino vigilado.** Registro A identificado por zona y registro, nombre completo y vigencia de su selección.
- **Colección de vigilancia.** Conjunto persistente de destinos, que puede estar vacío y comparte la configuración de sincronización.
- **Resultado por destino.** Momento de la comprobación, destino comprobado, IPv4 observada cuando está disponible y resultado o error.
- **Ciclo de sincronización.** Comprobación periódica del conjunto o manual de un destino, con progreso y resultados asociados.

## Criterios de éxito

### Resultados medibles

- **SC-001.** Con tres registros de al menos dos zonas, los tres permanecen vigilados tras recarga y reinicio; retirar uno conserva exactamente los otros dos.
- **SC-002.** En un ciclo con IP válida, registros coincidentes, diferentes y con error, el 100 % de los elegibles recibe una comprobación; solo se escriben los diferentes que siguen autorizados y los fallos no impiden comprobar los demás.
- **SC-003.** Con IP pública inválida o no disponible se producen cero escrituras. Tras retirar un destino se inician cero escrituras nuevas para él.
- **SC-004.** Una instalación con un destino e intervalo guardados conserva ambos sin intervención del administrador al pasar a la vigilancia múltiple.
- **SC-005.** En pruebas de altas y bajas concurrentes sobre registros distintos, se conservan todos los cambios confirmados, no hay duplicados y se observa un máximo de un ciclo activo.
- **SC-006.** Al consultar el panel tras un ciclo mixto, cada destino muestra su resultado y los totales coinciden con esos resultados. Una solicitud manual válida comprueba exclusivamente el destino solicitado.

## Supuestos

- «Dominios» incluye nombres raíz y subdominios representados por registros A existentes. Se amplía la funcionalidad de `003-sincronizar-dominio`, sustituyendo su restricción de un único destino.
- Todos los destinos siguen la misma IPv4 pública del servidor y comparten el intervalo global. No se incluyen IP de origen ni intervalos distintos por dominio.
- Se reutilizan el administrador, la integración de Cloudflare y las zonas ya autorizadas. No se añaden proveedores ni credenciales distintas por destino.
- No se introduce un máximo de producto para destinos; la planificación deberá considerar los límites del proveedor sin prometer capacidad ilimitada.
- Quedan fuera IPv6/AAAA, creación o eliminación de registros DNS, selección masiva, notificaciones y una acción manual para sincronizar todo el conjunto.
- Se conserva la activación inicial al arrancar con destinos válidos y la aplicación del último intervalo confirmado. Esta fase define comportamiento; las decisiones técnicas se resolverán en el plan.
