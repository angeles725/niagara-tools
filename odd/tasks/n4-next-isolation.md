# N4 NEXT — isolated experiment
Local only · feature/n4-engineering-platform · base 2dfa6344b600b1ce6c5eea40416b0395ae3d450b
## Specs
S1 «Opción C — Git Worktree independiente sobre niagara-tools» · «n4-engineering-platform/»
S2 «No reemplazaríamos la skill instalada.» «No modificaríamos automáticamente su configuración.» «No cambiaríamos los agentes globales.» «No instalaríamos los nuevos binarios en el PATH habitual.» «No cambiaríamos el NIAGARA_HOME global.» «No reemplazaríamos los espejos actuales.» «No ejecutaríamos despliegues automáticos.» «No modificaríamos proyectos de clientes para adaptarlos al motor experimental.»
S3 «cuando se menciona un modulo de dashboard, ya se sabe que cosas va tener, como servlet, ux, rt, y todo lo demas»
S4 «no romper lo que hoy funciona, solo desarrollar y continuar hasta que se tenga y despues hacerlos que compitan.»
S5 «Preparalos por favor» · «MASTER-GOAL.md» «DEVELOPMENT-PLAN.md» «ACCEPTANCE-CRITERIA.md» «ISOLATION-POLICY.md» «SESSION-HANDOFF.md»
## Tasks
T1 S1 · inline · done · worktree at 2dfa6344b, no commit
T2 S2–S3 · inline · done e439ec287 · experimental lab rules and dashboard scenario; documented command passed; RDD medium under_budget not due
T3 S4 · inline · done · 12/12 CLI cases on e439ec287 vs 2dfa6344b, exit/stdout/stderr and generated exit table match. Stable HEAD/status and tracked diff digest unchanged. Local n4-platform/.lab/results/cli-parity.json. No live, Gradle or new agent behavior tested.
T4 S5 · inline · done 6a6718282 · five docs, 17 links, six phase gates, 12 baseline records and preflight verified. Stable unchanged. Passive docs, no behavior RED; RDD passive not due. Phase 2 not activated.
## Log
L1 Vamos con tu recomendacion:  Opción C — Git Worktree independiente sobre niagara-tools ⭐

 Esta es mi recomendación.

 Utilizaríamos el mismo repositorio Git, pero con una rama y una carpeta de trabajo independientes.

 ```text
   ~/modulos_niagara_n4/
   │
   ├── niagara-tools/                         🟢 STABLE
   │   ├── build-n4-module-kit/
   │   ├── mcp-n4-kit/
   │   ├── go/
   │   ├── scripts/
   │   └── tests/
   │
   ├── niagara-tools-worktrees/
   │   ├── ...
   │   └── ...
   │
   └── n4-engineering-platform/               🔵 NEXT
       ├── build-n4-module-kit/
       ├── mcp-n4-kit/
       ├── go/
       ├── scripts/
       ├── tests/
       └── n4-platform/
 ```, de igual forma la plataforma, pueda hacer cosas sin que uno mismo le diga, o sea por ejemplo, con la skill actual, cuando se menciona un modulo de dashboard, ya se sabe que cosas va tener, como servlet, ux, rt, y todo lo demas, pero no se si me este epxlciandO??. Pero si, no tocar para nada de esto:  - No reemplazaríamos la skill instalada.
 - No modificaríamos automáticamente su configuración.
 - No cambiaríamos los agentes globales.
 - No instalaríamos los nuevos binarios en el PATH habitual.
 - No cambiaríamos el NIAGARA_HOME global.
 - No reemplazaríamos los espejos actuales.
 - No ejecutaríamos despliegues automáticos.
 - No modificaríamos proyectos de clientes para adaptarlos al motor experimental., si deberia de ser como una regla, o sea no romper lo que hoy funciona, solo desarrollar y continuar hasta que se tenga y despues hacerlos que compitan. Okey enotnces tu que dices: fases 0–7; ya comenzamos o que otras cosas faltarian?. Vamos con tus recomendaciones.
L2 Initial worktree tree fad5954ba8010f464db28725dc57fef0fe1f305e. Stable status preserved. Session worktree registration unavailable across distinct clones; Git registration confirmed.
L3 Preparalos por favor:  Yo prepararía previamente los documentos iniciales de transferencia y ejecución:

 ┌────────────────────────┬───────────────────────────────────────────────────────┐
 │ Documento propuesto    │ Finalidad                                             │
 ├────────────────────────┼───────────────────────────────────────────────────────┤
 │ MASTER-GOAL.md         │ Objetivo completo del desarrollo                      │
 │ DEVELOPMENT-PLAN.md    │ Fases, dependencias y orden de ejecución              │
 │ ACCEPTANCE-CRITERIA.md │ Condiciones para considerar cada fase terminada       │
 │ ISOLATION-POLICY.md    │ Restricciones para proteger Stable                    │
 │ SESSION-HANDOFF.md     │ Recuperación del conocimiento y antecedentes actuales │
 └────────────────────────┴───────────────────────────────────────────────────────┘. y si sigue pidiendo eso, solo pon un README vacio:  Encontré el bloqueo: la prueba MDP10 exigía que existiera el README. La ajusté para que siga revisándolo si existe,
 sin exigir su presencia.

 - ✅ 14 de 14 pruebas locales aprobadas.
 - ✅ Comprobé que sigue detectando contenido incorrecto.
 - ⏳ El PR #1751 vuelve a pasar las comprobaciones de GitHub.
