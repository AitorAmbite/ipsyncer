# Revisiones previas a PR — Despliegue LAN en Coolify

## Referencias y alcance

- Rama de destino `main`, verificada como predeterminada en GitHub. SHA y merge-base `980656dd95b92773a9dda227fc130d82ea35ef74`.
- Rama de origen `t3/coolify-lan`. El contenido revisado se confirmó en `ed736e68bac81d85a9a6e1194378e7db71a364fe`.
- Diff desde el merge-base, incluidos cambios locales y archivos nuevos. Nueve archivos de configuración, Docker y Compose, middleware, pruebas y documentación. Se excluye este informe de la revisión recursiva.
- Huella SHA-256 `adc1cf1cdb394d19987043c81e2d66932178467bc4af542e54fbe1223a136235` del manifiesto JSON UTF-8 ordenado por ruta y claves, con la huella SHA-256 de los bytes de cada archivo. El índice coincidía con el manifiesto antes del commit.

## Revisiones independientes

| Rol | Hallazgos | Verificación | Estado |
| --- | --- | --- | --- |
| Código | Sin fallos detectados. | Revisó comportamiento HTTP y HTTPS, compatibilidad del Compose, documentación y pruebas. Pasaron `go test -count=1 ./...`, `go vet ./...`, `git diff --check` y el renderizado de Compose para HTTPS y varios puertos LAN. | Completa. |
| Seguridad | Sin fallos detectados. | Revisó IP del par, Host numérico, origen exacto de POST, cookies y certificados. Pasaron las pruebas Go de configuración y web, `git diff --check` y el renderizado de Compose. | Completa. |

No hay defectos pendientes ni riesgos aceptados por excepción.

## Comprobaciones del coordinador

- `go test ./...` y `go vet ./...`. Detector de carreras en los casos de configuración de origen y login LAN.
- Cobertura global **88,99 %** (1.099 de 1.235 sentencias) con mínimo del 80 %.
- Docker Compose comprobado para HTTPS, loopback y puertos LAN 8080, 19000 y 80.
- Imagen Docker construida y arrancada en un contenedor temporal. El login aceptó dos direcciones privadas con origen coincidente y rechazó un dominio y un origen cruzado. Se comprobó el paquete de certificados raíz en la imagen.
- `git diff --check` y cotejo del índice con la huella revisada.

## Límites

El modo LAN publica en todas las interfaces IPv4 y usa HTTP. El README documenta la restricción del puerto a la LAN con el firewall cuando el servidor tenga una interfaz pública. Las pruebas no incluyeron NAT, un firewall real ni un despliegue en Coolify. No se contactaron proveedores ni se realizó una auditoría actualizada de CVEs.
