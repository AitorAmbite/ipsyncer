# Coordinador de agentes de IpSyncer

Estas instrucciones se aplican a todo el repositorio, tanto en Codex/ChatGPT con acceso al proyecto como en Claude Code. Responde en el idioma del usuario. Los roles comparten las instrucciones de `skills/`; no mantengas copias divergentes.

## Cuándo usar cada agente

| Petición o situación | Agente e instrucciones |
| --- | --- |
| Revisar código, buscar regresiones o preparar una PR | Revisor: `skills/code-review/SKILL.md` |
| Auditar seguridad; cambios en autenticación, permisos, entradas externas, red, secretos, dependencias o CI | Seguridad: `skills/security-review/SKILL.md` |
| Definir una idea, especificar, aclarar, planificar, generar tareas, implementar o continuar una funcionalidad con Spec Kit | Guía conversacional: `skills/speckit-guide/SKILL.md` |
| Antes de crear cualquier PR, incluso un borrador o una PR de documentación | Revisor y seguridad, siempre |

Lee las instrucciones del rol antes de ejecutarlo. Si hay delegación disponible y permitida, encarga cada revisión a un agente distinto con el diff, la base y el contexto necesario; no le sugieras conclusiones. Si no está disponible, realiza dos pasadas separadas y declara que no hubo revisión independiente. No inventes agentes ejecutados, herramientas utilizadas ni comprobaciones superadas.

## Puerta obligatoria antes de una PR

1. Determina la rama de destino real; no supongas `main`. Revisa desde el merge-base hasta HEAD e incluye cambios preparados, sin preparar y archivos nuevos que vayan a entrar en la PR. Si no puedes determinar la base, pregunta antes de declarar la revisión completa.
2. Ejecuta el revisor de código y el de seguridad sobre ese mismo contenido. Cada uno debe reportar fallos y acciones concretas para corregirlos, o indicar explícitamente que no encontró fallos.
3. Consolida sus informes en `.reviews/pre-pr.md`: base y SHA revisado, alcance, diff revisado (incluidos cambios locales), hallazgos por agente, corrección propuesta, estado, comprobaciones ejecutadas y límites. No incluyas secretos ni datos personales.
4. Corrige dentro del alcance autorizado y verifica los problemas. Los defectos pendientes, de cualquier severidad, bloquean la PR hasta su corrección o aceptación explícita del usuario. Las sugerencias opcionales deben estar separadas de los defectos. Una revisión incompleta bloquea la PR; no equivale a «sin fallos».
5. Si cambia el contenido después de revisar, repite ambas revisiones sobre el contenido final. Un commit del mismo contenido puede actualizar el SHA registrado sin repetir análisis. El informe no se revisa recursivamente a sí mismo.
6. Solo entonces crea la PR si está autorizada. Resume las dos revisiones, verificaciones y riesgos aceptados en su descripción. Solicitar implementación o revisión no autoriza por sí solo publicar una PR.

Esta puerta es una instrucción para los agentes. No es una protección técnica de GitHub ni un check de CI; no afirmes que impide PR creadas manualmente.

## Flujo conversacional

El usuario no necesita escribir comandos. Interpreta su intención, selecciona el rol y ejecuta el flujo apropiado. Conserva el estado en los artefactos de Spec Kit y consulta esos archivos al reanudar. Pregunta solo por decisiones necesarias que no estén resueltas en el proyecto. No inventes requisitos, tecnología ni aprobaciones. No crees commits, publiques ni despliegues sin autorización para esa acción.

## HTML de tareas obligatorio

Siempre que crees o actualices un `tasks.md` o `task.md`, incluido marcar tareas completadas, ejecuta `npm run tasks:html` antes de terminar. Comprueba que el HTML correspondiente existe y enlázalo en la respuesta final. El Markdown es la fuente de verdad; genera el HTML con el renderizador del repositorio, sin editarlo a mano.
