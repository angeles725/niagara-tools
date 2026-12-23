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
T1 S1-S2 · parent · done · tracked NEXT continuity, isolation policy and retro · cd3321a3d, 2a080e682
T2 S3 · parent · done · bound temporary writes and regression test · a0898ad7d
T3 S4 · parent + explorer · done · read-only comparison and recommendations L6–L7 · no implementation commit

## Log
L1 Autorizo que apliques la auditoría que te envió la sesión niagara-research: versiona los documentos
 │ odd/tasks/next-*.md, nextprobe.md y n4-next-isolation.md y corrige la regla de ISOLATION-POLICY.md que lo
 │ impedía; pasa la retro de NextProbe que está en .lab/ a un lugar versionado; quita los bloqueos de firma, Gradle
 │ y TLS que ya no aplican; registra en S7 que Prueba_4_15 es de pruebas y que puedes hacer lo que quieras ahí;
 │ mueve las escrituras de /tmp a .lab con un test. Sobre los hooks con la caché compartida y los scripts Python que
 │ podrían duplicar Go, no cambies nada: tráeme tu recomendación y yo decido.
L2 Stable HEAD 2dfa6344b; preserve the existing .atl/ change and untracked .pi/. No edits to shared hooks or Python/Go restructuring. Only the temporary-file changes in S3 are authorized.
L3 At f7b3d76b5, 41 commits above Stable and 41 absent from local remote-tracking refs. No fetch or push. Preserve the two pending NextProbe proposals verbatim.
L4 S3: original runner report not reproduced. java_fixture and pure_timing already isolate HotSpot and scratch. next-platform L28: seven recovered worker logs counted in ignored .lab/recovered-logs-vI7IgOLi. Do not change the Go fallback contract.
L5 Separate RED: 3 Python test fixtures followed a cached default instead of the run directory, and the thermostat example used unqualified mktemp. GREEN: 2 scratch + 40 dispatch + 21 workloads + 14 console + 5 attribution + 6 metrics + 14 Java fixture + 24 timing tests. Timing initially failed because git add changed status during measurement; repeated without concurrent Git changes, 24/24 and status identical. strace found no /tmp write attempts in the three affected suites or the two local Java checks (.lab/workloads-audit-xyjPtD); this excludes host tooling.
L6 Recommendation only: keep shared hooks intact. .githooks/post-commit delegates with INSTALL_HOOKS_ENSURE=0; rebuilding kit-state can still populate shared binaries. post-merge:66–74 can also trim. Use an explicit NEXT environment for Git operations with GOCACHE, XDG_CACHE_HOME, TMPDIR and Go module directories under .lab; go/go-tool.sh:55 selects XDG_CACHE_HOME before HOME. Local commits resolved kit-state into .lab. Do not change shared Git configuration. Inventory reusable caches and unique evidence separately before any cleanup; no purge proposed for live lab state.
L7 Recommendation only: keep the external Python harnesses. Go puretest/run.go:95–100 cleans its own subdirectory; pure_timing.py:215–216,259 checks both scratch and JVM residue, including interrupted runs. dispatch measures CLI behavior, not a replacement CLI. console_summary emits counts, not the message rows of triageconsole. No equivalent Go implementation identified for full fixture generation, paired workloads or offline usage attribution. Retain both unless matched output, failures and privacy are proven. No changes to hooks, runners or Go in this audit.
