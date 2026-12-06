<img src="assets/icon.svg" width="64" height="64" alt="">

# IpSyncer

Created in [T3 Code](https://t3.codes).

## Agentes y Spec Kit

El coordinador de todo el repositorio está en [AGENTS.md](AGENTS.md). Claude Code lo carga mediante [CLAUDE.md](CLAUDE.md); Codex lo usa como instrucciones del proyecto. Esta configuración es del repositorio, no una instalación global para todos los proyectos del equipo.

Los tres roles comparten una sola fuente en `skills/`, registrada mediante enlaces en `.agents/skills/` y `.claude/skills/`. Claude también dispone de subagentes en `.claude/agents/`:

| Rol | Cuándo se usa |
| --- | --- |
| [Revisor de código](skills/code-review/SKILL.md) | Revisión de defectos y regresiones; obligatorio antes de una PR |
| [Seguridad](skills/security-review/SKILL.md) | Auditorías y cambios sensibles; obligatorio antes de una PR |
| [Guía de Spec Kit](skills/speckit-guide/SKILL.md) | Especificación, planificación, tareas, implementación y convergencia mediante conversación |

Spec Kit se ha inicializado con Specify CLI **1.0.12**, scripts Bash e integraciones Claude y Codex. Sus plantillas, scripts y flujo están en `.specify/`; los comandos oficiales se distribuyen como skills `speckit-*` para ambos asistentes. La CLI ya estaba instalada en el equipo. La [constitución](.specify/memory/constitution.md) recoge las reglas del proyecto.

Puedes pedir, por ejemplo:

- «Quiero que IpSyncer sincronice mi IP; ayúdame a definir la funcionalidad».
- «Aclaremos lo que falta y prepara el plan».
- «Divide el plan en tareas e impleméntalas».
- «Continúa con la funcionalidad en la que estábamos».
- «Haz todo el flujo de esta idea hasta que esté implementada y revisada».
- «Revisa el código y la seguridad; corrige los fallos antes de abrir la PR».

El asistente ejecuta los pasos correspondientes sin pedirte comandos. Abrir una PR exige ambas revisiones sobre el contenido final y un informe en `.reviews/pre-pr.md`, con fallos, acciones correctivas y verificaciones. Los defectos pendientes bloquean la PR salvo aceptación explícita. Esta regla guía al asistente; no constituye un bloqueo de GitHub para PR creadas manualmente.

En un chat sin acceso al repositorio, estos archivos no se cargan automáticamente. La configuración está preparada para Claude Code y Codex/ChatGPT con acceso al proyecto.

Referencias: [Spec Kit](https://github.com/github/spec-kit), [subagentes de Claude Code](https://code.claude.com/docs/en/sub-agents) y [skills de Codex](https://developers.openai.com/codex/skills/).

## Ejecutar IpSyncer

La aplicación sirve el login en `/login` y el panel privado en `/dashboard`. El panel lista registros A cuando la integración de Cloudflare tiene zonas configuradas.

Para probar localmente, copia `.env.example` a `.env` y proporciona una clave de firma aleatoria de al menos 32 bytes (por ejemplo, con `openssl rand -hex 32`) y una contraseña inicial para `admin`. Mantén ambos valores fuera de Git. La contraseña inicial debe ocupar entre 1 y 72 bytes. IpSyncer crea la cuenta al primer arranque y guarda su hash en SQLite. Tras el alta puedes retirar `IPSYNCER_ADMIN_PASSWORD`. Los reinicios conservan la cuenta y su contraseña aunque se proporcione otro valor.

Con Docker Compose, ejecuta `docker compose up --build` y abre `http://localhost:8080`. Por defecto, el puerto se publica solo en loopback y SQLite se guarda en el volumen `ipsyncer-db`. Para ejecutar desde el repositorio, carga esas variables en tu entorno, ejecuta `npm ci`, `npm run build:css` y `go run ./cmd/ipsyncer`. El CSS debe compilarse antes del binario para que se incluya en él.

En producción, sirve HTTPS mediante un proxy y configura `IPSYNCER_PUBLIC_ORIGIN` con el origen público exacto, sin barra final. Usa `IPSYNCER_COOKIE_SECURE=true`. Los intentos fallidos se limitan a cinco por IP de conexión en 15 minutos. Para limitar por cliente detrás de un proxy, configura `IPSYNCER_TRUSTED_PROXY_IP` con la IP exacta del proxy que conecta directamente a IpSyncer. Configura el proxy para sobrescribir `X-Forwarded-For` con la IP del cliente. Sin esa configuración, las conexiones que lleguen desde el mismo proxy comparten el límite. La sesión dura una hora y cerrar sesión borra la cookie del navegador. Una copia de un token emitido permanece válida hasta su caducidad.

Ejecuta `sh scripts/check-coverage.sh` para comprobar el mínimo del 80 % de cobertura de sentencias Go. La [guía de validación](specs/001-login-dashboard-jwt/quickstart.md) incluye la prueba del navegador.

### Coolify en la red local

Crea una aplicación **Docker Compose** desde este repositorio, usa `/compose.yaml`
y deja **Domains** vacío. En **Environment Variables**, configura:

```dotenv
IPSYNCER_LAN_PORT=8080
IPSYNCER_ADMIN_PASSWORD=<contraseña inicial>
IPSYNCER_JWT_SECRET=<salida de openssl rand -hex 32>
IPSYNCER_CLOUDFLARE_ENCRYPTION_KEY=<salida de openssl rand -base64 32>
```

Pulsa **Deploy** y abre `http://IP_DEL_SERVIDOR:8080` desde la LAN. Usa la IPv4
privada del servidor en el navegador. IpSyncer comprueba el origen de cada
petición usando esa dirección y el puerto configurado.
Deja vacíos `IPSYNCER_PUBLIC_ORIGIN` e `IPSYNCER_COOKIE_SECURE`.
La clave de Cloudflare solo es necesaria si usas la
integración. Conserva el volumen de SQLite y las claves entre despliegues.
Este modo usa HTTP en la LAN. Si el servidor también tiene una interfaz pública,
limita el puerto a la red local con el firewall y evita redirigirlo desde Internet.

### HTML de tareas (sin IA)

`npm run tasks:html` genera `tasks.html` junto a cada `specs/**/tasks.md`
(también admite `task.md` → `task.html`). El renderizador fijo no usa red,
modelos ni dependencias npm. Usa la plantilla de revisión de `scripts/tasks-html/`: fases,
progreso, filtros, etiquetas, comentarios y marcas de revisión locales. Escapa el
contenido del Markdown; no ejecuta HTML incrustado. Los comentarios y marcas se
guardan solo en el navegador; no modifican el Markdown ni el estado de las tareas. El mismo contenido y ruta producen los mismos
bytes, sin fechas de generación. Los HTML son derivados; se edita el Markdown.

Claude dispone del hook de comando en `.claude/settings.json`, tras herramientas
de escritura o shell; requiere cargar la configuración del proyecto al iniciar
la sesión. Fuera de ese hook, la conversión se ejecuta con `npm run tasks:html`.
Actualmente no hay un hook de Codex ni de Spec Kit configurado. No se utiliza
un observador de archivos ni un proceso permanente.
Los archivos HTML existentes no se borran si se elimina el Markdown.

### Token de Cloudflare

Entra en **Cloudflare** desde el panel, indica el tipo de token (usuario o cuenta),
consulta sus zonas, selecciona las que quieres gestionar y pulsa **Comprobar y guardar**.
No hay máximo de zonas. La comprobación tiene un presupuesto temporal; si no termina,
se informa de resultado parcial y no se guarda. No se modifica ningún registro DNS.

El token necesita Zone / Zone / Read y Zone / DNS / Edit sobre las zonas elegidas.
Las consultas permiten verificar credencial y lectura, pero no demostrar edición.
Si solo falta esa evidencia, el token se guarda con advertencia persistente;
no se presenta como completamente verificado. Denegaciones u otras incertidumbres
impiden guardar. Puedes sustituirlo o revalidarlo sin recuperar el secreto guardado.
Esta comprobación del token no ejecuta la sincronización.

Configura `IPSYNCER_CLOUDFLARE_ENCRYPTION_KEY` con 32 bytes aleatorios en base64,
distintos de la clave JWT, y reinicia el proceso o recrea el contenedor. Sin esa
variable, login y dashboard funcionan y la integración queda deshabilitada.
No guardes la clave en Git. El token se cifra con AES-256-GCM en SQLite;
conserva una copia protegida de la clave externa y otra del volumen de datos.
Perder o sustituir la clave impide descifrar tokens existentes. No hay rotación
automatizada. La variable está incluida en compose.yaml.

### Sincronización de varios dominios

En **Registros DNS**, elige una zona, localiza un registro A existente y pulsa
**Vigilar**. Puedes vigilar varios registros A de distintas zonas a la vez. Añadir uno conserva los demás. Cada destino permite **Quitar** o **Sincronizar ahora** y muestra su resultado individual. Todos siguen la misma IPv4 pública y comparten el intervalo; un fallo en uno no detiene los demás. La sincronización manual comprueba solo el elegido; si hay otro pendiente, el panel informa de la ocupación.

En **Ajustes**, guarda el intervalo en minutos enteros positivos. El valor
inicial es cinco minutos. El intervalo y el destino se guardan en SQLite y
persisten en el volumen de Docker. Al elegir un destino válido, arrancar
IpSyncer o cambiar el intervalo, el worker inicia una comprobación en cuanto
queda libre. Después espera el intervalo entre el final de una comprobación y
el comienzo de la siguiente.

IpSyncer consulta `https://api.ipify.org` desde el servidor para obtener su IPv4
de salida. Si es distinta del contenido del registro, el worker envía a Cloudflare
una actualización de ese campo. La primera comprobación puede actualizar el
registro inmediatamente. El panel muestra la última comprobación y distingue
espera, coincidencia, actualización y errores. La advertencia del token describe
la validación previa. Una actualización confirmada en el panel demuestra que
Cloudflare aceptó esa escritura para el registro seleccionado.

Al actualizar desde la versión de destino único, IpSyncer conserva ese destino y el intervalo mediante una migración transaccional. Antes de actualizar, detén el proceso y realiza una copia consistente del volumen SQLite. Para volver atrás, restaura esa copia junto con la versión anterior; no ejecutes el binario antiguo sobre la base migrada. La copia del destino heredado se realiza una sola vez: retirarlo no hace que reaparezca al reiniciar.

La sección de destinos vigilados es independiente del filtro y de la página del catálogo. Los contadores se refieren al último ciclo periódico: las altas posteriores quedan pendientes de comprobación y un ciclo manual no acredita la comprobación de todos los destinos. No hay un máximo funcional de registros, pero la duración del ciclo crece con la latencia y cantidad de destinos; se respetan los límites de Cloudflare. No se incluyen AAAA, proveedores adicionales ni intervalos por registro.
