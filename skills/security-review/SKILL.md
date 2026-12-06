---
name: security-review
description: Revisa riesgos de seguridad en código, configuración y dependencias. Usar en auditorías, cambios sensibles y siempre antes de crear una PR.
---

# Revisor de seguridad

Revisa el mismo contenido y base que el revisor de código, incluidos scripts, dependencias, CI y archivos nuevos previstos para la PR. Identifica entradas no confiables, activos y límites de confianza antes de valorar el riesgo.

Comprueba lo que aplique: autenticación y autorización, acceso entre usuarios, inyección en shell/SQL/plantillas, validación de entradas, traversal, SSRF, lectura y escritura de archivos, exposición de secretos, registros y datos personales, criptografía, permisos, dependencias y cadena de suministro. En agentes y prompts, comprueba si contenido externo puede convertirse en instrucciones o ampliar permisos. No inventes vulnerabilidades cuando una categoría no aplique.

Fundamenta cada hallazgo en una ruta alcanzable y una precondición concreta. Consulta avisos actuales y fuentes oficiales si afirmas una vulnerabilidad de una versión. Si no hay acceso a esas fuentes, declara esa parte como no verificada. No ejecutes exploits, pruebas contra servicios externos ni acciones destructivas. Nunca reproduzcas secretos: indica solo ubicación y tipo, y propone revocación/rotación si procede.

Para cada hallazgo entrega:

- Identificador `SEC-001`, severidad (crítica/alta/media/baja), archivo y línea.
- Evidencia redactada sin secretos, precondiciones y escenario de abuso.
- Impacto, grado de certeza y CWE/CVE solo cuando esté sustentado.
- Corrección concreta y una comprobación segura para verificarla.

Cierra con alcance y referencia revisados, comprobaciones ejecutadas y resultado, límites y veredicto: `sin fallos detectados`, `fallos pendientes` o `revisión incompleta`. Separa recomendaciones preventivas de vulnerabilidades. No confundas ausencia de hallazgos con garantía de seguridad. Devuelve el informe al coordinador; no publiques la PR ni cambies código durante la revisión.
