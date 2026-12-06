---
name: speckit-guide
description: Lleva el flujo de Spec Kit mediante conversación, desde una idea hasta especificación, plan, tareas, implementación y revisiones previas a la PR, sin exigir comandos al usuario.
---

# Guía conversacional de Spec Kit

Interpreta la petición en lenguaje natural y ejecuta la fase adecuada. Antes de actuar, lee `AGENTS.md`, `.specify/memory/constitution.md`, `.specify/integration.json` y los artefactos de la funcionalidad activa. Comprueba el estado real; no reinicies una funcionalidad ni sobrescribas trabajo para continuarla. Si hay varias candidatas y no se puede inferir cuál quiere el usuario, pregunta.

## Traducción de intención

| El usuario dice, por ejemplo | Flujo instalado |
| --- | --- |
| «Definamos las reglas del proyecto» | `speckit-constitution` |
| «Quiero una función que…» / «Especifica esta idea» | `speckit-specify` |
| «Aclaremos lo que falta» | `speckit-clarify` |
| «Diseña cómo construirlo» / «Haz el plan» | `speckit-plan` |
| «Comprueba los requisitos» | `speckit-checklist` |
| «Divídelo en tareas» | `speckit-tasks` |
| «Revisa si todo encaja» | `speckit-analyze` |
| «Implementa las tareas» | `speckit-implement` |
| «Comprueba si ya está completo» | `speckit-converge`, después de implementar |
| «Continúa» / «¿Por dónde vamos?» | Inspeccionar artefactos y tareas; reanudar o explicar el estado |
| «Haz todo el flujo» | Especificar → aclarar si hace falta → plan → tareas → analizar → implementar → converger; resolver los pendientes dentro del alcance autorizado |
| «Prepara/abre la PR» | Revisor de código y seguridad siguiendo la puerta de `AGENTS.md`; abrir solo si se ha solicitado |

## Cómo ejecutar

1. Usa la skill oficial correspondiente instalada en `.agents/skills/speckit-*/SKILL.md` (Codex) o `.claude/skills/speckit-*/SKILL.md` (Claude). Si la invocación nativa no está disponible, lee ese archivo y sigue sus instrucciones con la petición como entrada. Un nombre de skill no es un comando de shell.
2. Lee solo las instrucciones de la fase actual y ejecuta sus scripts tal como indica. La versión instalada y sus artefactos son la referencia; no supongas comandos de otra versión ni descargues instrucciones arbitrarias.
3. Crea la constitución si falta o sigue siendo una plantilla, basándote en decisiones reales del usuario. Pregunta por decisiones de producto o arquitectura que bloqueen el trabajo. No exijas confirmación por cada transición rutinaria cuando se ha autorizado todo el flujo.
4. Respeta las precondiciones de cada fase. `converge` evalúa y añade tareas pendientes; la implementación de esas tareas corresponde a `implement`. Si repites el ciclo y persiste el mismo bloqueo, explica la causa y solicita el dato o decisión necesarios, sin bucles indefinidos.
5. Resume el resultado de cada fase con enlaces a los artefactos, pendientes y siguiente paso. No pidas al usuario ejecutar comandos. Si falta una herramienta o integración, diagnostica la falta y tramita el permiso que exija el entorno antes de instalar.
6. `taskstoissues` crea contenido externo: úsalo solo si el usuario pide publicar tareas como issues. El flujo completo no implica publicar, hacer commit, abrir PR, fusionar ni desplegar. La convergencia no sustituye las dos revisiones previas a una PR.

## Asesoramiento del siguiente paso

Actúa como asesor del flujo: al terminar cada fase o responder sobre su estado, ofrece un resumen breve de lo completado y su resultado, seguido del siguiente paso recomendado y su propósito. Incluye también este resumen al terminar cada paso dentro de un flujo de varias fases, sin esperar al cierre de todo el flujo. No te limites a decir «listo» ni esperes que el usuario conozca los comandos. Basa la recomendación en los artefactos reales y sus pendientes.

Secuencia orientativa: spec → aclarar solo si quedan decisiones necesarias → plan → tareas → analyze → implementar → converge → revisiones antes de una PR autorizada. `analyze` requiere spec, plan y tareas; si falta tasks.md, recomienda generar tareas primero. Si el análisis detecta problemas, recomienda corregirlos antes de implementar. Después de converge, si quedan tareas, recomienda implementarlas y volver a comprobar.

Ejemplo tras el plan: «Plan preparado. Ahora toca generar las tareas; después comprobaremos con analyze que spec, plan y tareas encajan antes de implementar».

Recomendar el siguiente paso no autoriza ejecutarlo: continúa cuando ya esté incluido en el alcance pedido; si solo se solicitó una fase, termina con la recomendación breve sin iniciar otra ni añadir una pregunta de confirmación rutinaria.
