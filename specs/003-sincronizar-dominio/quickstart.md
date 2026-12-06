# Guía de validación — Sincronización de un dominio

Esta guía se ejecutará después de implementar la funcionalidad. Usar una base SQLite de pruebas y evitar credenciales o zonas de producción. Las pruebas automatizadas simulan Cloudflare e ipify para observar las solicitudes sin publicar cambios DNS.

## Preparación

1. Configurar el entorno local como explica [README.md](../../README.md), con SQLite separado y clave de cifrado de pruebas.
2. Compilar los estilos con `npm ci` y `npm run build:css`. Ejecutar `go test ./...`, `go vet ./...`, `go test -race ./...` y `sh scripts/check-coverage.sh`.
3. Arrancar con `go run ./cmd/ipsyncer` o `docker compose up --build`. Abrir `http://localhost:8080` e iniciar sesión.
4. Si se hace una prueba real, usar una zona de pruebas con un registro A reservado para esta validación y un token limitado a esa zona. Elegir ese destino autoriza que el primer ciclo cambie el contenido si la IPv4 pública es distinta.

## Recorridos

| Recorrido | Resultado esperado |
| --- | --- |
| Arrancar sin configuración de Cloudflare ni destino | Ajustes muestra 5 minutos. Registros DNS informa de que falta configuración y el worker no escribe. |
| Guardar una integración de pruebas, elegir zona, buscar y desplazarse por el listado | Se muestran únicamente registros A de la zona elegida. Seleccionar uno actualiza el indicador de vigilancia. Tras recargar y reiniciar, se conserva la pareja de IDs guardada. |
| Simular una coincidencia, un cambio de IPv4 y una respuesta inválida, en ese orden | Cero PATCH, un PATCH al registro seleccionado con solo `content`, y cero PATCH, respectivamente. El panel distingue sin cambios, actualizado y error. |
| Durante una espera, guardar otro intervalo | El ciclo se reactiva con el valor guardado. Al repetir el mismo guardado, la espera vigente se mantiene. Un valor inválido devuelve un error y conserva el anterior. |
| Mantener una comprobación abierta con el transporte de pruebas y confirmar tres intervalos distintos | Los guardados terminan durante la espera del ciclo. Solo se observa un ciclo activo. El siguiente usa el último intervalo confirmado. |
| Pulsar **Sincronizar ahora** con un destino válido durante la espera y durante un ciclo retenido | Se adelanta una comprobación, los duplicados se agrupan y la frecuencia guardada permanece. Una solicitud de una pestaña con revisión desactualizada devuelve 409. |
| Cambiar destino o retirar su zona mientras el worker está en la lectura previa | No se inicia un PATCH al destino sustituido. El nuevo ciclo usa solo la selección vigente. Si una escritura ya había empezado, el cambio de destino se confirma después. Si se renombra un registro entre el listado y el guardado, se rechaza la selección con HTTP 409. |
| Simular 404 firme de detalle, denegación de escritura y fallo temporal en casos separados | El 404 bloquea el destino y pide una selección válida. La denegación y el fallo temporal muestran un error y conservan la programación. Un timeout de escritura obliga al siguiente ciclo a releer el registro antes de decidir. |
| Cerrar sesión y enviar cambios de intervalo o destino | Las API rechazan el cambio sin alterar datos. Al iniciar sesión de nuevo se ve el último intervalo confirmado. |
| Detener IpSyncer durante una espera o una petición remota simulada | El cierre cancela el ciclo y espera al worker antes de cerrar SQLite. Al volver a arrancar se conserva la configuración. |

Los formatos y errores esperados están en los [contratos HTTP](contracts/http.md). Registrar aparte qué recorridos se ejecutaron con transportes simulados y cuáles se probaron en el navegador o con un proveedor real.
