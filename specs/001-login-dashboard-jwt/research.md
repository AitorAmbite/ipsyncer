# Investigación y decisiones

## Servidor y presentación

**Decisión**: Gin, html/template y JSON, un binario con recursos integrados. Tailwind v4 compilado con CLI; Node solo en construcción.
**Motivo**: Cumple la constitución sin SPA ni servidor frontend adicional.
**Alternativas**: Framework de componentes y CDN descartados por alcance y reproducibilidad.
**Fuentes**: [Gin](https://pkg.go.dev/github.com/gin-gonic/gin), [Tailwind CLI](https://tailwindcss.com/docs/installation/tailwind-cli).

## Persistencia y bootstrap

**Decisión**: database/sql y modernc.org/sqlite, sin CGO ni ORM. Índice único username e inserción que no actualiza ante conflicto.
**Motivo**: Compilación simple y bootstrap idempotente. La consulta previa permite arrancar sin secreto inicial si admin ya existe; la unicidad resuelve carreras.
**Alternativas**: Driver con CGO exige toolchain C; ORM añade complejidad innecesaria.
**Fuente**: [Driver](https://pkg.go.dev/modernc.org/sqlite).

## Credenciales y sesión

**Decisión**: bcrypt con coste inicial 12, medido durante implementación; límite 72 bytes sin truncamiento. golang-jwt/jwt/v5 con HS256, algoritmo permitido fijo, exp obligatorio, emisor y audiencia esperados y sujeto válido. Cookie HttpOnly/Secure/SameSite Strict; origen validado en POST.
**Motivo**: Login básico solicitado, sin refresh tokens ni sesiones persistidas. La firma usa secreto externo aleatorio de al menos 32 bytes.
**Alternativas**: Tokens en localStorage exponen credenciales a scripts; revocación global y renovación añaden estado fuera del alcance acordado. Argon2id requiere parametrización y formato adicionales; bcrypt ofrece API directa para este alcance con límite documentado.
**Fuentes**: [JWT](https://pkg.go.dev/github.com/golang-jwt/jwt/v5), [bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt), [Cookie](https://pkg.go.dev/net/http#Cookie).

## Datos del panel

**Decisión**: Proyección vacía explícita, sin tablas DNS ni adaptadores ficticios. null para información desconocida, 0 para cardinalidad de colecciones conocidas vacías.
**Motivo**: Cumple la petición sin construir integraciones no solicitadas. Una futura fuente real podrá alimentar el mismo contrato.
**Alternativas**: Semillas demo y simulación descartadas expresamente por el usuario.

## Versiones y límites

No hay dependencias previas en el repositorio. La implementación resolverá versiones compatibles soportadas y las fijará exactamente en módulos, lockfile e imágenes. No se afirma que se hayan instalado ni probado paquetes. No quedan decisiones de producto bloqueantes. Las fuentes oficiales anteriores fueron consultadas por el agente de investigación; no se han realizado auditorías de dependencias ni revisiones previas a PR.
