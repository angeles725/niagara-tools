# NextThermostat — linked control on Prueba_4_15

On 2026-12-19 the [fixture](../fixtures/NextThermostat/README.md) ran in Niagara 4.15.6.20. The station saved `NextThermostatLab` with both inputs at 22 °C and demand off. This is a simulation, not equipment control. No visual inspection or restart after adding the links is claimed.

## Repeat the observations

Open `Config → NextThermostatLab` in Workbench. Check that neither numeric writable is overridden. Change the **fallback** of `Temperature` and `Setpoint` in the order below, letting each update propagate. Read `Thermostat.temperature`, `Thermostat.setpoint`, `Thermostat.out` and `CoolingDemand.out`. Use the thermostat's Celsius units. The indicator is a local BooleanWritable at priority 16 with no downstream consumer.

| Temperature °C | Setpoint °C | Observed demand and indicator |
|---:|---:|---|
| 20 | 22 | off |
| 23 | 22 | on |
| 22 | 22 | on (held) |
| 21 | 22 | off |
| 22 | 22 | off (held) |
| 22 | 20 | on |
| 22 | 24 | off |
| 16.4 | 15.4 | on |
| 15.4 | 16.4 | off |

The two decimal rows were pairs of writes. Java tests separately pin the inclusive edges from both previous states; do not infer atomic delivery from a batch.

At 23/16.4, faulting temperature produced `false {fault}`. Clearing that fault alone triggered `true {ok}`; faulting setpoint alone switched demand to `false {fault}`. In both fault cases `CoolingDemand.in16` carried the fault, but `CoolingDemand.out` selected its null default, **not** a healthy false. Updating both values to healthy 22/22 together yielded on. The intermediate sequence was not measured. With both numbers fixed at 22, faulting and then clearing just the setpoint produced `false {fault}` then `false {ok}`, with the indicator back at `false {ok} @ 16`. Test recovery one input at a time.

## Persistence and validation limits

MCP verified link batch `5af3a8bef8e04e24b9d69502b9232d02`. `n4_list_links(validate=true)` reported `Duplicate link already exists.` three times (0/3 accepted). This diagnostic did not pass. Commissioning found three links, no unresolved source or multi-linked input and only the intentional terminal output. The saved XML contained these connections once each:

- `Temperature.out → Thermostat.temperature` (`h:7176a`)
- `Setpoint.out → Thermostat.setpoint` (`h:7176c`)
- `Thermostat.out → CoolingDemand.in16` (`h:7176e`)

Save `f11dd826579f48338d7af850595a6977` returned `persisted:true`. `config.bog` SHA-256 `d45c36af12c3e08de0e08ab5b6d248f719731cce6fd1ffb3359fe37a66745883` retained both numeric defaults and the four placements `2,2,15`, `2,16,15`, `24,5,20`, `52,5,18` respectively (Temperature, Setpoint, Thermostat, CoolingDemand). Post-save reads matched the healthy off state. Output is transient.

### MCP kit issue candidate (not filed)

On MCP-N4 0.9.5 (modified lab build), repeat the read-only `n4_list_links` call with `ord=station:|slot:/NextThermostatLab`, `depth=1`, `validate=true`. The observed summary was `{"checked":3,"valid":0,"invalid":3,"not_checked":0}`. All three reasons were `Duplicate link already exists.` Compare with the links section of `n4_commissioning_report` on the same folder and the saved XML. For example, `CoolingDemand` (`h:7176f`) contained one link:

```xml
<p n="Link" t="b:Link"><p n="sourceOrd" v="h:7176e" /><p n="relationTags" v="" /><p n="relationId" v="n:dataLink" /><p n="sourceSlotName" v="out" /><p n="targetSlotName" v="in16" /></p>
```

Investigate whether the validator asks about **adding** each already installed link rather than checking its current integrity. That is a hypothesis, not a confirmed cause. Do not recreate or remove links to clear the diagnostic.

## Build and restart evidence

Source `6588ff581` corrected the decimal comparison. Java 8, Slot-o-Matic, protected signing and the deployment gate passed (17 passes, two skips; report 39 passes, eight skips, one advisory). Staging rollback returned to absence. The installed rt JAR SHA-256 was `b1ad89112cf200ed94cc3215b65ee86d0eb787f85dc62f7973919e122e7ea1b3`; 15 model tests passed against the installed bytes. The earlier backup contained the pre-thermostat configuration, not a proven restore.

The installation restart took 124241 ms total. The original [NextProbe](NEXTPROBE-415.md) survived it with handle `71391`, placement `4,40,22` and live 32.0/212.0 °F readings. Both MinimalDash JARs and NextProbe still matched their recorded hashes. This does not test MinimalDash HTTP behavior.
