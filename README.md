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

La aplicación sirve el login en `/login` y el panel privado en `/dashboard`. El panel muestra los estados vacíos mientras no haya una fuente de registros DNS.

Para probar localmente, copia `.env.example` a `.env` y proporciona una clave de firma aleatoria de al menos 32 bytes (por ejemplo, con `openssl rand -hex 32`) y una contraseña inicial para `admin`. Mantén ambos valores fuera de Git. La contraseña inicial debe ocupar entre 1 y 72 bytes. IpSyncer crea la cuenta al primer arranque y guarda su hash en SQLite. Tras el alta puedes retirar `IPSYNCER_ADMIN_PASSWORD`. Los reinicios conservan la cuenta y su contraseña aunque se proporcione otro valor.

Con Docker Compose, ejecuta `docker compose up --build` y abre `http://localhost:8080`. El puerto se publica solo en loopback y SQLite se guarda en el volumen `ipsyncer-db`. Para ejecutar desde el repositorio, carga esas variables en tu entorno, ejecuta `npm ci`, `npm run build:css` y `go run ./cmd/ipsyncer`. El CSS debe compilarse antes del binario para que se incluya en él.

En producción, sirve HTTPS mediante un proxy y configura `IPSYNCER_PUBLIC_ORIGIN` con el origen público exacto, sin barra final. Usa `IPSYNCER_COOKIE_SECURE=true`. Los intentos fallidos se limitan a cinco por IP de conexión en 15 minutos. Para limitar por cliente detrás de un proxy, configura `IPSYNCER_TRUSTED_PROXY_IP` con la IP exacta del proxy que conecta directamente a IpSyncer. Configura el proxy para sobrescribir `X-Forwarded-For` con la IP del cliente. Sin esa configuración, las conexiones que lleguen desde el mismo proxy comparten el límite. La sesión dura una hora y cerrar sesión borra la cookie del navegador. Una copia de un token emitido permanece válida hasta su caducidad.

Ejecuta `sh scripts/check-coverage.sh` para comprobar el mínimo del 80 % de cobertura de sentencias Go. La [guía de validación](specs/001-login-dashboard-jwt/quickstart.md) incluye la prueba del navegador.
