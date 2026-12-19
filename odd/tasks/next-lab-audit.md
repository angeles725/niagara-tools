# NEXT lab audit
Worktree n4-engineering-platform · feature/n4-engineering-platform

## Specs
S1 «versiona los documentos
 │ odd/tasks/next-*.md, nextprobe.md y n4-next-isolation.md y corrige la regla de ISOLATION-POLICY.md que lo
 │ impedía; pasa la retro de NextProbe que está en .lab/ a un lugar versionado;»
S2 «quita los bloqueos de firma, Gradle
 │ y TLS que ya no aplican; registra en S7 que Prueba_4_15 es de pruebas y que puedes hacer lo que quieras ahí;»
S3 «mueve las escrituras de /tmp a .lab con un test.»
S4 «Sobre los hooks con la caché compartida y los scripts Python que
 │ podrían duplicar Go, no cambies nada: tráeme tu recomendación y yo decido.»

## Tasks
T1 S1-S2 · parent · in progress · tracked NEXT continuity, isolation policy and retro · commit pending
T2 S3 · parent · pending · bound temporary writes and regression test · commit pending
T3 S4 · parent · pending · read-only comparison and recommendations · no implementation commit

## Log
L1 Autorizo que apliques la auditoría que te envió la sesión niagara-research: versiona los documentos
 │ odd/tasks/next-*.md, nextprobe.md y n4-next-isolation.md y corrige la regla de ISOLATION-POLICY.md que lo
 │ impedía; pasa la retro de NextProbe que está en .lab/ a un lugar versionado; quita los bloqueos de firma, Gradle
 │ y TLS que ya no aplican; registra en S7 que Prueba_4_15 es de pruebas y que puedes hacer lo que quieras ahí;
 │ mueve las escrituras de /tmp a .lab con un test. Sobre los hooks con la caché compartida y los scripts Python que
 │ podrían duplicar Go, no cambies nada: tráeme tu recomendación y yo decido.
L2 Stable HEAD 2dfa6344b; preserve the existing .atl/ change and untracked .pi/. No edits to shared hooks or Python/Go restructuring. Only the temporary-file changes in S3 are authorized.
L3 At f7b3d76b5, 41 commits above Stable and 41 absent from local remote-tracking refs. No fetch or push. Preserve the two pending NextProbe proposals verbatim.
