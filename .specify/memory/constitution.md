# Constitución de IpSyncer

## Principios fundamentales

### I. Intención y trazabilidad

Las funcionalidades DEBEN responder a las necesidades expresadas por el usuario.
Las especificaciones, planes y tareas DEBEN ser coherentes y permitir reanudar el trabajo.
No se DEBEN inventar requisitos ni decisiones de arquitectura.

### II. Calidad verificable

Los cambios DEBEN preservar los contratos existentes, salvo cambios de contrato explícitos,
y verificarse con comprobaciones proporcionales a su comportamiento y riesgo.
Los informes DEBEN distinguir comprobaciones ejecutadas de supuestos y límites.
Las comprobaciones de endpoints DEBEN contemplar el formato de respuesta acordado: HTML o JSON.

### III. Seguridad

No se DEBEN incluir secretos en código, informes ni registros. Los cambios DEBEN respetar
los límites de confianza y los permisos del entorno. Las vulnerabilidades detectadas DEBEN
incluir una acción de corrección y una forma segura de verificarla.

### IV. Dos revisiones antes de cada PR

Antes de crear cualquier PR, incluido un borrador, se DEBEN ejecutar el revisor de código
y el de seguridad sobre el contenido final. Ambos DEBEN reportar fallos y acciones correctivas.
Los fallos pendientes bloquean la PR hasta su corrección o aceptación explícita del usuario;
una revisión incompleta también bloquea. Los detalles operativos están en `AGENTS.md`.

### V. Flujo conversacional compartido

Claude Code y Codex DEBEN usar las instrucciones compartidas de `skills/`. El usuario puede
dirigir Spec Kit hablando, sin conocer comandos. Cada fase DEBE conservar sus resultados
en los artefactos del proyecto y respetar el alcance autorizado.

### VI. KISS: simplicidad primero

Se DEBE elegir la solución más sencilla que satisfaga los requisitos actuales.
No se DEBEN introducir capas, servicios, frameworks o dependencias para necesidades hipotéticas.
Toda complejidad adicional DEBE justificarse en el plan con el problema concreto que resuelve
y la razón por la que una alternativa más simple resulta insuficiente.

### VII. DRY: una sola fuente de verdad

Las reglas de negocio, validaciones y configuraciones compartidas DEBEN tener una única
fuente de verdad. La lógica repetida con el mismo significado DEBE centralizarse en funciones,
paquetes o plantillas pequeños y claros. No se DEBEN unificar conceptos distintos solo porque
su código se parezca; las abstracciones DEBEN conservar la claridad exigida por KISS.

## Stack tecnológico y restricciones

- **Lenguaje principal: Go (Golang).** La lógica de aplicación y el servidor DEBEN
  implementarse en Go.
- **HTTP y web: Gin.** Los endpoints de API y las rutas que sirven páginas web DEBEN
  gestionarse con Gin.
- **Base de datos: SQLite.** La persistencia relacional del proyecto DEBE usar SQLite.
  La elección del driver y de herramientas de acceso a datos se DEBE justificar en el plan
  según KISS; esta constitución no impone un ORM.
- **Presentación: HTML plano.** Las páginas DEBEN usar HTML servido desde el servidor;
  se permiten plantillas HTML de Go para reutilizar vistas. No se DEBE introducir una SPA
  ni un framework de componentes de frontend sin una modificación explícita de esta decisión.
- **API: JSON plano.** Los endpoints de datos DEBEN intercambiar JSON directamente,
  con estructuras documentadas y tipos de contenido HTTP acordes al formato de cada ruta.
- **Despliegue: Docker.** La aplicación DEBE estar dockerizada. La construcción y ejecución
  del contenedor DEBEN documentarse y los datos de SQLite DEBEN persistir fuera del ciclo
  de vida del contenedor mediante un volumen.
- **Estilos: Tailwind CSS v4.** Los estilos de la web DEBEN construirse con Tailwind v4.
  Las herramientas de compilación de CSS no cambian la elección de Go como lenguaje principal.

Las versiones concretas de Go, Gin, SQLite y las herramientas auxiliares se DEBEN fijar
en los archivos de dependencias o de construcción al implementar el proyecto. Tailwind DEBE
permanecer en la versión mayor 4. Cambiar estas elecciones requiere una enmienda explícita.

## Flujo de desarrollo

La guía conversacional DEBE consultar el estado y ejecutar las fases instaladas de Spec Kit
según la intención del usuario: especificación, aclaración cuando sea necesaria, plan, tareas,
implementación y convergencia.

Antes de implementar, el plan DEBE comprobar el cumplimiento del stack, KISS y DRY y documentar
las decisiones técnicas necesarias. Las tareas DEBEN reflejar esas decisiones y las verificaciones
correspondientes. Las plantillas genéricas de Spec Kit no autorizan introducir otro stack.

La convergencia no sustituye las revisiones de código y seguridad. Publicar, crear commits,
abrir PR, fusionar o desplegar requiere autorización para esa acción. Las dos revisiones DEBEN
verificar el cumplimiento de esta constitución y de la puerta descrita en `AGENTS.md`.

## Gobernanza

Esta constitución recoge las decisiones del proyecto que DEBEN cumplir las especificaciones,
planes, tareas y revisiones. Las instrucciones de mayor prioridad y los permisos del entorno
siguen aplicándose.

Las enmiendas DEBEN ser explícitas, registrar su motivo e impacto y mantener alineados
`AGENTS.md`, `CLAUDE.md` y los roles compartidos cuando les afecten. Se DEBE conservar la fecha
de ratificación original y actualizar la fecha de modificación al enmendar el documento.

La versión DEBE seguir versionado semántico: MAJOR para retirar o redefinir principios de forma
incompatible; MINOR para añadir principios, restricciones o ampliar materialmente las reglas;
PATCH para aclaraciones editoriales sin cambios de significado.

**Versión**: 1.2.0 | **Ratificada**: 2026-12-06 | **Última modificación**: 2026-12-06
