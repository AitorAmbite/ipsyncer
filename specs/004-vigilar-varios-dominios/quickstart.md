# Guía de validación — Vigilancia múltiple

Esta guía se ejecutará después de implementar; los resultados siguientes son expectativas, no comprobaciones ya realizadas.

## Preparación

Usar las variables de `.env.example`, una base SQLite de pruebas, Go 1.26 y las dependencias fijadas del repositorio. No usar tokens ni registros de producción. Para validación automática, simular Cloudflare y detección de IP mediante los dobles existentes. Para la prueba manual real, preparar tres registros A descartables en dos zonas permitidas y guardar la integración desde el panel. Las comprobaciones pueden escribir inmediatamente.

Para levantar la aplicación desde la raíz con las variables ya cargadas:

```sh
npm ci
npm run build:css
go run ./cmd/ipsyncer
```

Abrir `/login`, iniciar sesión y entrar en Registros DNS. Consultar [contracts/http.md](contracts/http.md) para cuerpos y códigos y [data-model.md](data-model.md) para invariantes; no editar SQLite mientras el proceso esté activo.

## Comprobaciones automáticas

```sh
go test ./...
go test -race ./...
go vet ./...
sh scripts/check-coverage.sh
npm run build:css
git diff --check
```

Esperado: pruebas y vet sin errores, ninguna carrera detectada, cobertura global mínima del 80 %, CSS generado y diff sin errores de espacios. La implementación debe añadir casos de regresión relevantes antes de considerar superada la funcionalidad.

## Escenarios de aceptación

1. **Migración (historia 1 / SC-004)**: abrir una base de la versión anterior con destino, resultado e intervalo guardados. Confirmar destino e intervalo conservados; retirar el destino, cerrar y reabrir dos veces. No reaparece. Repetir con destino nulo y bloqueado. Una migración fallida no deja estructuras ni datos parcialmente aplicados.
2. **Colección (historia 1 / SC-001)**: añadir tres registros en dos zonas, repetir uno, recargar y reiniciar. Permanecen exactamente tres. Retirar uno conserva dos. Un alta inválida no altera ninguno. Retirar un bloqueado funciona con el proveedor inaccesible.
3. **Ciclo mixto (historia 2 / SC-002)**: con dobles, proporcionar una IP común; primer destino coincide, segundo difiere, tercero falla y cuarto es válido. Exactamente una consulta de IP por ciclo; cero escrituras para el primero, actualización del segundo y comprobación del cuarto pese al fallo del tercero. Verificar que se conservan TTL, nombre y proxy.
4. **Sin IPv4 (SC-003)**: simular timeout, contenido inválido o IPv6. Cero escrituras y error común reflejado sin éxitos ficticios. El siguiente ciclo puede recuperarse.
5. **Carreras (SC-003/005)**: detener un ciclo antes de escribir, retirar ese destino o cambiar integración y liberar la barrera. No empieza escritura incompatible. Si la escritura ya empezó, la baja puede esperar, pero tras confirmarse no comienza otra. Cambiar un destino no cancela los restantes. Retirar y recrear una pareja hace que solicitudes/resultados antiguos sean rechazados.
6. **Cambios de colección (SC-005)**: altas/bajas desde dos pestañas y una validación de alta retrasada. Las operaciones confirmadas se conservan. Una intención obsoleta devuelve conflicto, sin reenvío automático; añadir durante un ciclo se atiende en el siguiente.
7. **Temporización**: un doble lento demuestra timeout por registro y atención de los posteriores sin agotar un presupuesto global de 25 segundos. Nunca dos ciclos activos. Cambiar varias veces el intervalo aplica el último valor confirmado al quedar libre. No acumular ticks. Respetar Retry-After sin insistir en red para destinos posteriores.
8. **Panel (historia 3 / SC-006)**: ver todos los vigilados aunque el catálogo filtre otra zona; errores por registro, fechas y totales coherentes. Altas nuevas aparecen pendientes. Tras un ciclo manual, no se atribuye éxito periódico a otros destinos. Verificar etiquetas y mensajes sin HTML ejecutable procedente de nombres externos.
9. **Manual**: pedir uno mientras hay ciclo activo; queda en cola y después solo comprueba ese destino. Repetidos se agrupan; otro destino recibe manual_busy. Retirar/recrear el solicitado impide ejecutar la petición vieja. Reiniciar elimina cola efímera y conserva resultados.
10. **Autorización y compatibilidad**: sesión ausente, origen inválido, zona fuera de alcance y nombre cambiado no mutan selección. La ruta singular antigua devuelve 410, incluido target:null, sin borrar ninguno. Una comprobación coincidente no convierte la advertencia DNS Edit en permiso demostrado.

## Datos y vuelta atrás

Antes de desplegar una futura implementación, detener el proceso y copiar el volumen SQLite de forma consistente. No arrancar el binario antiguo sobre la base migrada: usar la copia previa junto con su versión si se requiere rollback. Esta planificación no autoriza despliegue ni modifica bases existentes.
