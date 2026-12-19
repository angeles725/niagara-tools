# NextThermostat — NEXT lab
Branch feature/n4-engineering-platform · Prueba_4_15 only

## Specs
S1 Accepted assistant proposal: «podemos crear un módulo más complejo, con entradas modificables, lógica de control y conexiones entre componentes.»
S2 User approval: «Si dael» in reply to the assistant's «¿Quieres que haga alguna otra prueba en la estación?»
S3 «es una station de pruebas
 por lo que puedes hacer lo que quieras»

## Tasks
T1 S1 · parent · done · simulated thermostat, tests and build · 6093b7f98 + 6588ff581
T2 S2-S3 · parent + verifier · done · deployed 6588ff581; station start 124241 ms, NextProbe read-back 32.0 / 212.0 °F
T3 S1-S3 · parent · done · linked trial and persistence · f7b3d76b5

## Log
L1 Si dael: ¿Quieres que haga alguna otra prueba en la estación? Por ejemplo, podemos crear un módulo más complejo, con entradas modificables, lógica de control y conexiones entre componentes.
L2 Previous direction: «Tu continua». Use the new install's restart for NextProbe persistence. Design: isolated cooling simulation, numeric temperature and setpoint links, 1 °C half-band. No field equipment. Risk: item 5 (lab install).
L3 Lab .lab/thermostat-TECofH7Z isolated from NextProbe. Initial orient-guard blocked outside Cliente; moved build group under isolated home/modulos_niagara_n4/Cliente, passed. RED javac missing CoolingDemand; GREEN all 11 Java 8 checks. Existing WB 44672 and station 30208; prior NextProbe and backup hashes verified.
L4 Save and backup MCP f323812e3fad4dbbaa0613f67ca02aa4 verified. Prueba_4_15-20261219T223524Z.zip matched SHA-256, 0600, recovered config.bog identical (CRC passed) with existing NextProbe h:71391. No new components yet.
L5 First report failed L3 (Baja-free class outside model). Relocated CoolingDemand to model, fixed map and fresh test compilation; all 11 passed.
L6 Initial build passed after moving model: 39 PASS, 8 skips, 1 advisory; 17 verify passes. Independent verifier mxuzzpdh-j-bf95 approved 6093b7f98 offline. Review R3-1 caught 16.4 vs 15.4. RED reproduced assertion. GREEN 15 cases after decimal comparison 6588ff581. Review review-80e89ec33f9a9270 closed.
L7 Independent mxv04cqh-k-t0gw compared 6093b7f98 vs 6588ff581 on decimal edges: original failed 52/12808 and 608/128008; corrected 0 failures. Protected build3: gate 17/0/2; 39 PASS, 0 FAIL, 0 WARN, 8 SKIP, one advisory. Java 8 tests passed against signed jar b3247ea7cc8740119ba277575456da857c2664a2c93f70fd92322074220e83b3.
L8 Protected stage rollback, live install, byte comparison and 15 installed tests passed. NextProbe persisted after restart. See n4-platform/docs/NEXTTHERMOSTAT-415.md for hashes, links, transitions, fault behavior and limits.
L9 MCP journal 22/22 verified batches since 22:46Z. Save f11dd826579f48338d7af850595a6977; BOG exact multiset (three links), positions, numeric defaults verified. checkLinks duplicate warning remains; commissioning only found the intentional terminal output. No visual or second restart claim.
