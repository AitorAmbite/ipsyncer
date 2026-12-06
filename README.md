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
