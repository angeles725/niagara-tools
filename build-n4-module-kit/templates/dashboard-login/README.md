# templates/dashboard-login

The overlay `scaffold-module.sh --type dashboard` adds to the `-rt` part: a `BLoginTemplate` subclass, the pure
classes behind it (`login/model/`), the service that applies it at station start and the page assets.
`files/` is copied into the module; `fragments/` is merged into its plumbing files. This README is not emitted.
The doctrine is in `types/dashboard.md` § The module ships its own login.

## The rules are in kitCommon

`SchemeChoice`, `LoginRedirect` and `LoginAssets` are thin adapters: the scheme rule, the redirect target and the
asset path check are the cores `LoginScreen` and `SafePaths` of the `kitCommon` module (`templates/kit-common`), which
the scaffold emits as `<group>/kitCommon` and the `-rt` gradle file depends on (`api(project(":kitCommon-rt"))`). The
adapters' tests stay here; the cores' own tests are in `kitCommon-rt/srcTest`. `run-pure-test.sh` puts
`kitCommon/kitCommon-rt/src` on the source path of the module's parts, so the tests below compile in the emitted module.

## Expected WARN rows

The `lint-private-api-import` WARNs on `BModuleALoginTemplate` and `LoginRequest` are expected: the web session,
`LoginSupport` and the stock login page have no `javax.baja` API. On a Niagara version change, rebuild, retest the login
on a station and repin the `web-rt` `vendorVersion` floor.

## Start never fails

`BModuleAService.stationStarted()` calls `LoginActivator.apply` and the station-save scheduling through
`LoginActivation.guarded`. Any `Throwable` (an `Error` from a template type that fails to load, such as
`ExceptionInInitializerError` or `NoClassDefFoundError`) is logged as a WARNING and the station keeps the login it
had. Only a `VirtualMachineError` is rethrown. `LoginActivationTest` pins it with an injected `Error`.
Request handling (`write`, `LoginRequest`) is not part of the start path and is unchanged.

## autoSetup: what the service adds at station start

`BModuleAService` has a boolean `autoSetup` slot (default true). `stationStarted()` does not run it: the setup walks
components, and a start sequence must stay short (devguide `execution.html`: keep `started()` short, spawn the lengthy
work). It schedules the hidden `runAutoSetup` action once with `Clock.schedule` (`SETUP_DELAY_MS`, 3 s), and that
action calls `setup.AutoSetupActivator.apply(this)` through the same `LoginActivation.guarded`, skipped when the
service stopped or `autoSetup` was switched off meanwhile. The login's change and the setup's change each ask for
the station save; the second request replaces the pending ticket, so one save covers both. A scheduled callback
still runs on the shared engine thread, after the start: its cost is the setup's walk, kept small below. Three
steps, each guarded on its own, none changing or removing what exists:

- wire-sheet positions: every component below the service (recursively) without a `wsAnnotation` gets a `WsGrid`
  cell in slot order, READONLY like Workbench;
- alarm classes (`<Module>_Warning`, `<Module>_Alarm`): added under the AlarmService when no class of that name
  exists anywhere below it, linked alarm to routeAlarm to the ConsoleRecipient found by type;
- the ux servlet (`<Module>:<Module>Servlet`): added beside the service only when a walk of the component tree (never
  `Sys.getServices`) finds none, the type resolves with `BTypeSpec.make(...).getResolvedType()` and the slot name is
  free. The walk starts below the service's parent and stops at the first servlet (`AutoSetup.anyInTree`), so a
  station that already has it beside the service reads a few components; only a station with none there is walked
  from its root.

The decisions are the pure `setup/model/AutoSetup` (with `WsGrid`, the kit's one copy in `templates/kit-common`, shared
with `templates/ws-placement`) and are pinned by `AutoSetupTest` and kit-common's `WsGridTest`. `AutoSetupActivator` itself uses Baja types and has no pure test; it is
compiled by the module's build. Rename the two alarm classes (or add more) in `AutoSetup.CLASSES` to the names the
module's points use. The `-rt` gradle file gains `api(":alarm-rt")`.

## The first screen is the same for every user name

`SchemeChoice` picks the screen after the user name from the station's configured authentication schemes, not from a
lookup of the requested user, so an unknown name and a known one see the same page:

- every configured scheme is digest: the custom password page, for every name;
- any other scheme is configured (LDAP, single sign-on, two-factor) or the list cannot be read: Niagara's own page
  (`LoginView.Screen.STOCK`), for every name. Two-factor accounts use the stock login.

The custom page runs SCRAM (`login.js`, `wireLogin`) and then goes to `/j_security_check/` without posting the
password, which only a digest scheme answers; shown to an LDAP user it would make their sign-in fail. The server's
scheme has to stay the one that authenticates. To get the custom page on a station that has another scheme, keep
every account on digest and remove the other schemes; or set `applyLogin` false and clear
`Services/WebService.loginTemplate`.

## Other behaviour

- Asset paths with `..`, a backslash, `%` or a leading `//` are normalised away before lookup (`LoginAssets`).
- A page hit with no web session creates none: the dashboard target goes in the `niagara_origin_uri` cookie.
- A SCRAM exchange that gets no answer in 20 s (`LOGIN_TIMEOUT_MS` in `login.js`) enables the button again and shows a
  notice; a late answer still goes on to `/j_security_check/`. `DLT6` pins it.
- A forced password change over plain http shows a notice, not the form, and `login.js` refuses to submit it unless
  the page was loaded over `https:`.
- The forced-change screen's strength rules cross from Niagara as a plain `PasswordStrength` DTO
  (`LoginRequest.strengthOf` is the one place that reads the user's scheme); `PasswordStrength.json` builds the page's
  JSON from it, so `PasswordStrengthTest` runs without Baja.
- Pure tests: `run-pure-test.sh --all <rt dir>`; `SchemeChoiceTest` pins the scheme rule.
