# Guía de validación prevista

Usa esta guía para ejecutar y verificar la implementación. Los resultados comprobados se registran en [validation.md](validation.md).

## Requisitos y configuración

Go de la versión fijada en go.mod, Node/npm según el Dockerfile y Docker Compose. Copiar la configuración de ejemplo en .env.example y proporcionar secretos propios fuera del repositorio.

Para el binario local, usa `IPSYNCER_ADDR=127.0.0.1:8080` e `IPSYNCER_DB_PATH=./data/ipsyncer.db`, como en `.env.example`. Docker configura internamente `IPSYNCER_ADDR=:8080` e `IPSYNCER_DB_PATH=/data/ipsyncer.db` y publica el puerto solo en loopback. En ambos modos, configura `IPSYNCER_PUBLIC_ORIGIN` (origen exacto), `IPSYNCER_JWT_SECRET` (aleatorio, mínimo 32 bytes), `IPSYNCER_ADMIN_PASSWORD` (solo al crear admin), `IPSYNCER_COOKIE_SECURE=true` en producción. HTTP local requiere origen http://localhost:8080 y cookie Secure=false explícitos. Para conservar el límite por cliente detrás de un proxy, configura `IPSYNCER_TRUSTED_PROXY_IP` con la IP exacta del proxy inmediato y haz que el proxy sobrescriba `X-Forwarded-For` con la IP del cliente. No imprimir los secretos ni escribirlos en ejemplos versionados.

## Ejecución

Desde raíz: `npm ci`, `npm run build:css`, `go test ./...`, `go test -race ./...`, `go run ./cmd/ipsyncer`. Para contenedor: `docker compose up --build`; Compose monta /data como volumen y recibe configuración externa. El Dockerfile fija las versiones de las imágenes de construcción y ejecuta el binario sin root.

## Escenarios

1. Base nueva y secreto admin: arrancar, entrar como admin con la contraseña suministrada y comprobar dashboard vacío sin IP ni registros inventados.
2. Reiniciar con contraseña inicial distinta o ausente: acceso conserva la contraseña original y la base tiene exactamente un admin. Cubrir también arranques concurrentes con prueba de integración.
3. Base nueva sin contraseña inicial: arranque falla con mensaje accionable sin secretos; no se sirve acceso anónimo.
4. Probar contraseña errónea y usuario inexistente: mismo error 401. Tras cinco fallos desde el mismo peer, 429 y Retry-After. Probar origen ajeno y cuerpos inválidos.
5. Sin cookie, JWT alterado y expirado: dashboard redirige; API devuelve 401 JSON. Cookie válida permite ambos. Verificar HttpOnly, SameSite y Secure en HTTPS.
6. Cerrar sesión y volver atrás/recargar: no mostrar contenido privado. Comprobar cabeceras no-store. La prueba de caducidad usa reloj controlado sin esperar una hora.
7. Simular fallo del almacenamiento en pruebas: 503 y estado de error distinto del vacío; no añadir una ruta de fallo al producto.
8. Revisar a 360 y 1440 px, teclado, etiquetas, foco y Mostrar/Ocultar; no hay enlaces rotos hacia páginas no incluidas, actividad simulada ni botones que afirmen sincronizar.
9. Reiniciar contenedor conservando volumen: cuenta persiste; un volumen nuevo requiere configuración inicial otra vez.

Los contratos de entrada/salida están en [contracts/http.md](contracts/http.md). Las pruebas usan bases temporales y credenciales aisladas, nunca semillas demo en producción.

## Cobertura mínima obligatoria

Ejecutar `sh scripts/check-coverage.sh` desde la raíz. Debe generar coverage.out y devolver éxito únicamente con cobertura global ponderada de sentencias Go >=80 %, incluyendo paquetes de aplicación sin tests directos. Un resultado inferior bloquea la validación. Registrar porcentaje y resultado en validation.md; el informe no sustituye las comprobaciones del navegador.

## Prueba reproducible del navegador

Con el CSS compilado, ejecuta `go build -o ./ipsyncer ./cmd/ipsyncer`. Instala Playwright 1.65.2 en una carpeta temporal con `npm install --prefix /tmp/ipsyncer-browser playwright@1.65.2`, instala Chromium con el CLI de ese paquete y ejecuta `NODE_PATH=/tmp/ipsyncer-browser/node_modules node scripts/check-browser.cjs ./ipsyncer`. La prueba arranca una instancia temporal en loopback con SQLite aislado, comprueba los datos vacíos reales del servidor y después intercepta las respuestas de prueba para probar filtros y recuperación de errores en el navegador.
