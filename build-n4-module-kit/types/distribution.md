# Distribution — OEM packaging, `.dist` bundles, install-time migration

How Niagara packages platform releases (`.dist`), what an OEM vendor overlay
contains, trust-cert deployment for production, BOG schema-safety on upgrade,
version stamping, station templates, AX→N4 migration readiness, station backup and fleet
provisioning, release packages, and the client documentation deliverable.

This doc is the **packaging and field-delivery** companion.
For signing gates and `verify-module.sh`, see `build-verify.md`.
Which profile jars a host holds, which Software Manager operations stop the station or reboot the host, and NRE
memory on a JACE: `types/platform.md`. [ev: retro devguide415-r2-packaging-platform-signing Δ9]
Shipping a tag dictionary with a module (ExportTags copies a tag, it is no proxy): `types/logic.md` § Ship a tag dictionary.

---

## 1 · Module JAR vs distribution `.dist` — two orthogonal artifacts

| Artifact | What it is | What it carries | Author |
|---|---|---|---|
| `<mod>-rt.jar` | a signed module archive | your types, code, resources | module author (you) |
| `<name>.dist` | a ZIP with `META-INF/dist.xml` | JRE, NRE, OS images, JACE/Atlas firmware — **not module code** | Tridium / OEM |

A `.dist` is the vehicle for **platform-level upgrades** pushed from the
Supervisor to a field controller. A module JAR never travels inside a `.dist`;
it is deployed separately through `modules/`. `[ev: corpus B1023]`

---

## 2 · `dist.xml` metadata contract

`META-INF/dist.xml` governs how the Supervisor installs the bundle.
Critical attributes — wrong values corrupt field devices:

| Attribute / Element | Type | Effect / Gotcha |
|---|---|---|
| `@name` | string | display name in the Supervisor distribution manager |
| `@version` | string | the bundle version |
| `@vendor` | string | vendor identity |
| `@reboot` | boolean | `true` reboots the controller after install; a missing attribute reads `false` (`DistributionManifest.java:130`) |
| `@noStation` | boolean | **GOTCHA:** `true` = the installer stops EVERY running app (stations and Sedona) before it commits; a missing attribute reads `false` (install while running). `noStation` is the shipped alias of the devguide's `noRunningApp` (`DistributionManifest.java:87`); 22 of 26 shipped 4.15.6.20 dists set it `true`. Workbench asks first and aborts the install on "no" |
| `@noRunningStation` | boolean | `true` stops stations only (Sedona keeps running); implied by `noStation`/`noRunningApp` (`DistributionManifest.java:79`) |
| `@absoluteElementPaths` | boolean | `true` treats payload paths as absolute on the target; otherwise relative to install root |
| `@osInstall` | boolean | `true` = the bundle replaces OS-level firmware (JACE QNX, Atlas snap); installer validates compatibility |
| `@updateDaemonBinaries` | boolean | `true` = the daemon binary itself is replaced; it does not reboot by itself (the one shipped example, `nre-core-win-x64.dist`, sets `reboot="false"`) |
| `<dependencies>` | child | ordered list of prerequisite dists; Supervisor validates before install |
| `<provides>` | child | capabilities this dist advertises (used by dependent dists) |

**Always write `reboot` and `noStation` explicitly** in a dist we build: the devguide says both default
to true (devguide `distribution.txt:86,88`), the code reads a missing attribute as false, so only an explicit value means the same to both readers.
A dist that replaces jars a running station has loaded sets `noStation="true"` (or `noRunningStation="true"`
to spare Sedona). `[ev: corpus B1023 §1023.7]` `[ev: corpus B1318 §1318.3 C1-C2]` `[ev: corpus B1345]`
`[ev: retro devguide415-r2-packaging-platform-signing Δ1]` `[ev: retro devguide415-r3-packaging-extension-control Δ1]`

---

## 3 · Supervisor-as-installer (push model)

The Supervisor is the install tool for field controllers (JACE, Atlas):

1. Upload the `.dist` to the Supervisor distribution manager.
2. The Supervisor pushes it to the target controller through the Software Manager. (`installDist.query` is
   not a message: it is the installer's question whether this Supervisor acts as an installation tool.)
3. The controller validates `dist.xml` (@version, @dependencies, @osInstall compatibility) `[INFER]`.
4. On success it pulls the payload and applies it; `@reboot`/`@noStation` govern restart `[INFER]`.

**Gotcha:** a `.dist` whose `@noStation=false` (or missing) and `@reboot=false` that still
touches station files is installed under the running station and can corrupt it. Test the
`@noStation`/`@reboot` pair against the actual payload contents before shipping.
`[ev: corpus B1023 §1023.1]` `[ev: corpus B1345]`

---

## 4 · OEM overlay anatomy — step-11 last-write-wins

An OEM distribution is assembled by merging an `overlay/` tree over the stock
Niagara install. Installer step 11 is the merge; every OEM file silently
**overwrites** the corresponding Tridium file with no diff or backup.

| Overlay path | Carries | Notes |
|---|---|---|
| `overlay/modules/` | OEM module JARs pre-installed | present on every fresh station |
| `overlay/etc/brand.properties` | vendor name, product name, version string | shown in Workbench About and splash |
| `overlay/security/certificates/` | OEM trust certs (see §5) | must match the signing cert used to sign the OEM modules |
| `overlay/defaults/workbench/newStations/` | station templates (`.ntpl`) for OEM commissioning (see §8) | one file = one new-station template in Workbench |
| `overlay/conversion/` | firmware-level AX↔N4 conversion `.dist` bundles | JACE/Atlas conversion; not a station-migration vehicle |
| `overlay/cleanDist/` | factory-reset `.dist` | restores the controller to a clean baseline; not a migration vehicle |

`[ev: corpus B1026 §1026.2-1026.3, B1025]`

---

## 5 · OEM vendor trust certificates for production

**Format is Tridium-proprietary XML, NOT X.509.**

A production JACE or Atlas enforces `moduleVerificationMode=medium` (the
compile-time default) and requires a cert from the station trust store to
validate the module's signing chain.

### Cert file layout in `overlay/security/certificates/`

```
overlay/security/certificates/
  <Vendor>.certificate        # Tridium-proprietary XML: DSA PUBLIC key + signature; the only file shipped there
```

The `.certificate` file is a **DSA public key** in Tridium's XML envelope — no
private key, no PEM, no X.509 DER. The signer holds the private key in the
build environment only. `[ev: corpus B1027 §1027.4]`

### Development path

During development, import the self-signed dev cert into the **Workbench user
trust store** (`<user_home>/security/cacerts.jceks`). The production cert goes
into the station's trust store through the overlay; it is never hand-imported
into a production JACE. `[ev: corpus B18 §18.2.2]` Which signature statuses each verification mode accepts, and
how to read a host's mode: `build-verify.md` § Signing per deploy target. `[ev: retro devguide415-r2-packaging-platform-signing Δ6]`

**The default dev key (no signing block in the build):** the plugin's `LocalSigningProfile` signs with a
self-signed alias `Niagara4Modules` (keytool lists it lower-case) in `~/.tridium/security/niagara.signing.jceks`
(type JCEKS), RSA-3072, valid 365 days, refreshed at 183. The store password sits in clear text in
`niagara.signing.xml` beside it: read key names only, never print it. `[ev: corpus B1417 §1417.1]` `[ev: retro course-recordings Δ3]`

- **`.jceks` vs `.jks` is decided by the profile XML, not the Niagara version.** Every 7.x signing plugin (7.3.40 → 7.6.22)
  auto-creates the default profile as JCEKS → `niagara.signing.jceks`. A profile XML without `niagara.signing.storetype`
  is read as JKS → `niagara.signing.jks`; only the legacy 4.1.5 plugin (shipped beside 7.x in 4.13/4.14) or a
  `convertProfileKeystoreType` run writes such a profile. The 4.15 devguide's `.jks` is stale for 7.x-created profiles.
  `[ev: corpus B1420 §1420.4]`
- **Several signers are fine; the Tridium pin is not negotiable.** The module verifier accepts a jar when ANY one of its
  signers validates (`ModuleManager.verifyModuleSignature`), and a self-signed signer is refused only in `high` mode.
  But classes under `com/tridium/` or `javax/baja/`, and every class of a module whose `module.xml` declares
  `<java-permissions>`, must chain to the Tridium Platform Key (`ModuleClassLoader` `shouldCheckTpk`, `NModule`
  `checkTpk`), so an integrator cannot re-sign ("co-sign") such a module with their own CA and have it trusted.
  `[ev: corpus B1420 §1420.5]`

- **Release builds turn the default profile off** (`allowDefaultProfile.set(false)` in the ROOT signing block, `build-verify.md`
  § Build target & plugin version): with it on, a failed HSM/token login silently falls back to the dev key and the build stays
  green. `[ev: corpus B1417 §1417.1]`
- **An untrusted module stops the whole station, not only its component:** a station whose `.bog` holds a component
  from an untrusted module does not start. Test trust first by opening the module in a Workbench palette; after
  raising the verification mode, look for a trust prompt hidden behind other windows. `[ev: corpus B1417 §1417.1]`
- **Niagara 5 removes the `low` verification mode:** every module must be validly signed by a trusted cert, so a
  module that only loads on a `low` supervisor is not N5-ready (METHODOLOGY § Version and N5 readiness).
  `[ev: corpus B1417 §1417.3 u]`

### Hard signing gate (permission groups)

Six groups (`REFLECTION`, `ACCESS_CLASS`, `MBEAN_PERMISSION`,
`THIRD_PARTY_PERMISSION`, `PROTECTION_DOMAIN`, `HSM_SIGNING`) need a signed module
whose cert the installation trusts, in every `moduleVerificationMode`; without it
the station drops the group with a WARNING (`Skipping element`).

Install-side limits: every permission a module requests is granted today, with no per-group revocation; the only
remedy for an unwanted grant is to uninstall the module. Never edit the policy files under `bin/` by hand: that
breaks the installation signature and the NRE no longer starts. `[ev: corpus B1417 §1417.2]` `[ev: retro course-coverage Δ9]`

→ Full signing gate details and `skipModuleValidation` semantics are in
`build-verify.md §Signing per deploy target`. Do not duplicate here.

`[ev: corpus B18 §18.3-18.4]` `[ev: corpus B1312 §1312.3 C1-C2]`

### Signing-profile build-triage

A missing or renamed signing alias does NOT fail the build uniformly — the outcome is
**profile-type-dependent** (bytecode-corroborated in `niagara-plugins-7.6.17.jar`):

| Profile type (`niagara.signing.profileType`) | Missing alias behavior | Build result | Station load result |
|---|---|---|---|
| `LocalSigningProfile` (dev default) | auto-generates a self-signed dev cert | **SUCCEEDS** — jar signed but untrusted | **FAILS** — `ValidationException` (BLD1 trust failure) |
| `RestrictedSigningProfile` (CI/release) | `IllegalArgumentException` | **FAILS** at build time | — |
| Any profile, profile FILE missing | `ProfileNotFoundException` | **FAILS** at build time | — |
| `requireSigning=false` (default), no aliases | UNSIGNED jar | SUCCEEDS | succeeds on DEV station, fails on production JACE |

**Deferred-failure trap:** a `LocalSigningProfile` with a missing alias ships a jar that the build
reports as GREEN but the station rejects at load time with an untrusted-cert `ValidationException`
(BLD1). The tell-tale symptom is "build signed OK, station refuses the module". Verify
`niagara.signing.profileType` in `~/.tridium/security/niagara.signing.xml` and confirm the intended
alias is present in the keystore before a release build.

`[ev: retro module-hardening-reqexec-closed-deltas Δ3]`

`lint-gradle-userhome.sh` WARNs on a `gradle.properties` that sets `user.home` in `org.gradle.jvmargs` or
`systemProp`: a running daemon ignores both, so the signing plugin still reads the real `~/.tridium`.

### Restricted signing — the template, an internal CA, a hardware token `[ev: corpus B1234 §1234.2-1234.5]`

**When:** a jar that must load at `moduleVerificationMode=high`, or that a customer or Tridium requires CA-signed.
Start from `templates/signing-restricted.gradle.kts`. A development or throwaway-key build keeps
`templates/signing-root.gradle.kts`: same two blocks and gradle properties, so lint-structure L15/L16 read both alike.
The template is that root block plus the profile-file settings the block cannot enforce.
`[ev: devguide security/codeSigning.txt:59-78]`

- **Why a self-signed key is not enough:** at `high` a signer chain of length 1 (subject = issuer) is refused; the
  CSR round trip below gives a chain that passes. `[ev: corpus B1234 §1234.4]`
- **The June-2023 rule:** since 1 June 2023 CA industry rules require a code-signing private key on tamper-resistant
  hardware (FIPS 140-2 Level 2 or Common Criteria EAL 4+: USB token, HSM, secure cloud). The devguide says "mid-2023,
  all commercial certificate vendors require HSMs" (`codeSigning.txt:189`). A bought certificate therefore means a
  token (below); an **internal CA** stays the cheap route, at the cost of someone managing it (course deck 5;
  `codeSigning.txt:141`).
- **Internal-CA recipe** (Lab 5; run from the gradle root, profile path outside the repository):
  1. `gradlew createProfile --profile-path <profile.xml>`: writes the keystore and the settings file, no keys yet.
     Plugin 7.6.17 writes a `RestrictedSigningProfile` (corpus B1249 §1249.3); plugin 7.6.22 [not verified].
  2. In the profile XML set `niagara.signing.dname` (C, ST, L, O; Lab 5 drops OU; `CN=${alias}`) and add
     `niagara.signing.standardtsa` (an RFC 3161 SHA-256 server) so the jar still validates after the cert expires.
  3. `gradlew generateCertificate --profile-path <profile.xml> --alias <alias>`: a self-signed key in the store.
  4. `gradlew exportCertificate --profile-path <profile.xml> --alias <alias> --csr-only --pem-file <alias>.csr`;
     the CA signs it and returns a PEM or PKCS file with the full chain (concatenate the PEMs if it sends parts).
  5. `gradlew importCertificate --profile-path <profile.xml> --alias <alias> --pem-file <alias>.pem` (answer "yes" to
     the untrusted-reply prompt). `[ev: devguide codeSigning.txt:20-57,153-173]`
     `[ev: course Lab Instructions.txt:878-1018]`

  Then wire the template (alias and profile as gradle properties), run `gradlew clean`, then `gradlew jar`.
- **Trust the CA on every host that loads the jar:** import the CA PEM into the Workbench **User Trust Store**
  (Tools > Certificate Management). A station run from the Workbench user home shares it; a station in a Platform
  Daemon Home or on a remote device needs it through `Config > Services > PlatformServices > CertManagerService`.
  Verify in Tools > Module Info (green check, then the signer certificate).
  `[ev: course Lab Instructions.txt:833-876,1019-1039]`
- **Hardware token (PKCS11), as far as verified:** profile type `JarSignerSigningProfile`, a Java `.properties` file
  (not XML) that spells out the `jarsigner` command, one `jarsigner.args+=` argument per line (`-keystore NONE
  -storetype PKCS11 -providerClass sun.security.pkcs11.SunPKCS11 -providerArg <cfg> -signedjar ...`). The token
  password sits in `<profile>.credentials` beside it. The same `niagaraSigning{}` block loads it; the alias is the
  one the token reports. Install and test the vendor driver first; a modern 64-bit JDK with PKCS11 support works.
  `allowDefaultProfile.set(false)` makes a missing token fail the build instead of using the dev key (the silent
  fallback is noted above). Debug with `gradlew jar --info`: it prints the jarsigner command; run it alone first.
  The keys are in the template's footer. Source: devguide `codeSigning.txt:189-276`, the 4.15 `hsmSigningExample`
  `security/niagara.signing.properties`, `[ev: corpus B1234 §1234.5]`. **[not verified]:** a build against a real
  token, and plugin 7.6.22 with a non-jar archive (corpus B1234-G2).
- **Preflight the JDK:** the HSM example requires a full JDK, and a 4.15 build needs a full JDK 8. List what Gradle
  can find with `gradlew -q javaToolchains -Porg.gradle.java.installations.auto-detect=true` (devguide
  `build.txt:217`); `toolbelt/preflight.sh --toolchains` runs that check on the POSIX route (`build-verify.md`,
  the bullet "The Windows route picks its JDK from Gradle's toolchains").

### Signature-failure triage pivot `[ev: retro module-hardening-failure-modes-deltas Δ10]`

A `ClassNotFoundException` during module load frequently has a ROOT cause of `ValidationException` deeper in the log. When you see a `ClassNotFoundException` on a module class, **grep the station log for `ValidationException`** FIRST before diagnosing a missing class:

| Log message | Root cause | Fix |
|---|---|---|
| `"No code signers found"` | jar is **unsigned** | sign the jar; check `requireSigning` in `niagara.signing.xml` |
| `"Error validating cert path"` | signer cert is **not trusted** by the station | import the cert into the station's trust store, or use Rebuild Module Signatures in Platform Software Manager |

**Triage pivot:** compare `moduleVerificationMode` across the failing station and a working station. If one is `low` (skip validation) and the other is `medium` or `high` (enforce trust chain), the failure is a trust mismatch, not a missing class. Fix the trust chain; do not lower the verification mode in production.

---

## 5b · `runtimeProfile` valid-set and corrupt-module trap `[ev: retro module-hardening-failure-modes-deltas Δ14]`

`runtimeProfile` in `module.xml` (generated from `<MOD>-rt.gradle.kts` by the plugin) is a **Java enum** — `RuntimeProfile.valueOf(string)` parses it case-sensitively. The EXACT valid values are:

| Value | Meaning |
|---|---|
| `rt` | real-time station profile |
| `ux` | browser/HMI profile |
| `wb` | Workbench profile |
| `se` | service edition profile |
| `doc` | documentation profile |

**Silent failure mode:** an invalid or misspelled value (e.g. `"RT"`, `"runtime"`, `"wb-rt"`) causes `RuntimeProfile.valueOf()` to throw `IllegalArgumentException`; the manifest parser swallows it into `BModuleStatus.corrupt` — the **only visible symptom at station boot is "module corrupt"** with the typo cause buried in the log. Always grep the module-load log for `IllegalArgumentException` before concluding that a module is mysteriously corrupt.

**Rule:** validate `runtimeProfile` in `module-include.xml` against the five exact lowercase values above before a production build. The Gradle plugin copies the string verbatim; it does NOT validate enum membership.

---

## 6 · BOG schema-safety matrix on module upgrade

The station decodes saved `.bog` data at boot using the **current** module JAR.
Class and slot changes to an already-deployed type have exact survival semantics.
Rule of thumb: **ADD, never retype.**

| Change | Survival | Field impact |
|---|---|---|
| ADD new slot | Safe | new slot gets default value; existing rows unaffected |
| REORDER slots | Safe | `.bog` binding is by NAME, not ordinal |
| RENAME slot | **Orphaned** | old name creates an orphan child; new slot gets default; data is NOT migrated automatically |
| RETYPE simple slot (saved value no longer parses) | **OUTAGE** | decoder throws unwrapped; station fails to start until the data is repaired (a retyped complex slot reverts to its default instead) |
| REMOVE simple slot (leaf value) | **Lossy** | value is silently discarded at load; no error |
| REMOVE complex slot (sub-component) | **Shunt** | recreated as a dynamic slot under the old name, value preserved |
| Enum tag rename / remove | **OUTAGE** | stored ordinal maps to a missing label; decode throws |
| Type missing (module removed/renamed) | **Lossy** | `warningAndSkip("Type not found")`: the subtree is skipped and the station boots; a missing cross-module class that a deployed type needs is fatal (`Missing class`) for every instance |

**Complex migration recipe (the safe path):**

```java-pseudo
// In the NEW module:
//  1. ADD the replacement slot with a new name.
//  2. In started(), read the old slot (still present) and write the new one.
//  3. Deprecate the old slot with @deprecated in the lexicon; REMOVE in the NEXT release.
@Override public void started() throws Exception {
    super.started();
    if (get(oldSlot) != null && get(newSlot).isDefaultValue()) {
        set(newSlot, get(oldSlot));   // migrate once; old slot still decodes
    }
}
```

`[ev: corpus B754 §754.5-754.7]`

### Restore direction rule `[ev: retro module-hardening-failure-modes-deltas Δ9]`

`verifyDependencies` is a **FLOOR check**: it validates that the installed module version is ≥ the manifest's declared minimum, NOT that the versions exactly match.

| Restore direction | Result |
|---|---|
| OLDER `.dist` onto a NEWER station | **SAFE** — installed version ≥ manifest minimum; restore proceeds |
| NEWER `.dist` onto an OLDER station | **FAILS** — installed version < manifest minimum; dependency check rejects the restore |

**Rule:** deploy in the older-onto-newer direction only. Document the intended deploy direction in module release notes. Never validate restores in only one direction — a NEW `.dist` onto an OLD station is the typical field failure. `ignoreDependencies` bypasses the check (emergency use only; document why).

---

## 7 · Module version stamping for a suite

### Where to set the version

Set `defaultModuleVersion` in the **GROUP** `build.gradle.kts` (the one that
applies to all sub-projects). Never set it per-part `.gradle.kts` — the GROUP
setting propagates automatically. `[INFER — kit convention; B755 §755.4 covers only the BVersion relation bits]`

### 3-part floor, not 4-part build-stamp

```kotlin
// build.gradle.kts (GROUP root)
defaultModuleVersion("X.Y.Z")          // ✅ 3-part floor — the MINIMUM version
// vendorVersion="4.14.0.100"          // ❌ 4-part includes build stamp — fails L7
```

A 4-part build stamp (`4.14.0.100`) sets a specific version floor, not a
minimum. Any field controller running an older build stamp is refused.
The 3-part form (`4.14.0`) means "any 4.14 build at or above base 0".

### `BVersion.MEETS_MINIMUM`

`BVersion` (`com.tridium.install`, `MEETS_MINIMUM` = 115) is the install-time dependency check: a minimum passes
for a later, equal or more/less specific version, not an earlier one. A runtime guard compares
`javax.baja.util.Version` with `compareTo` (not `==`):

```java
Version actual = Sys.loadModule("mymod").getVendorVersion(RuntimeProfile.rt);
if (actual == null || actual.compareTo(new Version("1.3.0")) < 0) {
    throw new IllegalStateException("mymod 1.3.0 or later required");
}
```

`[ev: corpus B755 §755.4]`

---

## 8 · Station template `.ntpl` for OEM commissioning

A `.ntpl` file is a ZIP containing a pre-configured station BOG
(`template.bog`) plus a `template-manifest.xml` that declares the template's
display name and description.

### Placement

```
overlay/defaults/workbench/newStations/
  MyProductStation.ntpl     # appears in Workbench: File › New Station › …
```

Workbench scans `<niagara_home>/defaults/workbench/newStations/` at launch
and lists every `.ntpl` it finds in the New Station wizard. An OEM `.ntpl`
pre-configures the driver network, alarm classes, history extensions, and
service slots an OEM product needs — eliminating per-unit manual wiring.

`[ev: corpus B1021, B1024 §1024.4]`

### Check

A station template's manifest root carries `isStation="true"`. `toolbelt/lint-ntpl-manifest-deps.sh
[--niagara-home <dir>] <module-root>` (sub-check `ntpl-station`) FAILs a `.ntpl` under a `newStations/` directory
whose manifest lacks it, next to its checks of every shipped `.ntpl` (both entries present, a well-formed manifest,
dependencies declared or shipped: `types/logic-authoring.md` § Shipping a template module). A station template
lists the stock modules its station uses: pass the installation, or those rows are WARN.
`[ev: retro gate-followups-and-template-lints Δ8]`

### Upgrading a deployed template: what survives

Upgrade, downgrade and redeploy run one station job (`template:TemplateService.submitUpgradeJob`,
`UpgradeUtil.upgrade`, template-rt): it saves the instance's data, **removes the deployed root**, copies the new
`.ntpl` in under the same name, then restores what it saved. The guide's warning holds: local changes inside the
instance are wiped (`Templates/UpgradingADeployedTemplate`).

- **Restored:** the root's wire-sheet position, display name and plain properties (not transient, not
  components); the templateConfig values (properties neither readonly nor hidden) and passwords; links into and
  out of the instance and links from outside to its children; relations, tags and px-edit values; each history
  extension's `historyName` and `enabled`. A trend keeps its id only when the restored extension is enabled,
  resolves the same name and has the same record type and interval: it then adopts the history that the removal
  left orphaned; otherwise the old data is renamed `<name>_cfg0`. See `types/logic-authoring.md` § History identity,
  rule 5. `[ev: code history-rt javax/baja/history/ext/BHistoryExt.java:595-633]`
  `[ev: code history-rt javax/baja/history/db/HistoryDatabaseConnection.java:194-222]` `[ev: corpus B1485 §1485.5]`
- **Lost:** every component added, removed or renamed inside the instance; every value set inside it that is not
  a config; links between children the new version does not have; history extensions added there by hand.

So a value an operator must keep across upgrades is an exposed config, never a slot edited inside the instance.
The station needs the `TemplateService` and `JobService`, and installing a template needs the `-wb` runtime
profile (`Templates/InstallingAnApplicationTemplate`); the template's modules must be on the platform first.
`n4_list_templates` (mcp-n4) reports each instance's version and signature drift before an upgrade.
`[ev: issue #991]`

---

## 9 · AX→N4 migration readiness

The migration tool is an **offline tool operation**, not a runtime hook. Key rules:

| Rule | Detail |
|---|---|
| N4 module must exist first | Run `install` or overlay-deploy the N4 JAR **before** running migrate; the migration tool resolves the new type at startup |
| `BModuleRemovalConverter` handles removals | Handles cases where a module is removed entirely and not replaced; does NOT handle type replacements (that requires a custom `BIBogElementConverter`) |
| Replacements need `BIBogElementConverter` | Write a concrete `BIBogElementConverter` type whose `getConvertTypes()` names the old AX type specs; `ConverterRegistry` finds it through the type registry and remaps those types to new N4 types |
| Migration is offline | `migrator-wb` reads an AX station backup `.dist` and writes a new N4 station folder; it is not a hook in the normal station load |
| What migrates | Station `.bog` (per-type converters), Px files, alarm and history databases, users (permissions → roles), provisioning, LDAP/keytab, Program objects, lexicons; protocol converters ship as separate `*Migrator-wb` modules (BACnet, oBIX, SNMP, video, …) |
| What does NOT migrate | AX licences and TLS certificates (export them first), dropped modules (EAS, FLR, Dust, rdbDb2, Fox/HTTP/Lon tunneling, OpenADR, legacy video), and any custom module that has no N4 build yet |

`[ev: corpus B1024 §1024.3-1024.5, B405]`

---

---

## 10 · Station stuck at boot — Platform Software Manager recovery

When a station refuses to boot because of a bad or wrong-version module (unsigned/untrusted per
BLD1/BLD7, bad manifest, incompatible version), recovery is a **Platform-level operation** performed
while the **station is DOWN** (the platform daemon must be running):

### Recovery procedure

1. Connect Workbench to the **Platform node** (not the station node).
2. Open **Platform > Software Manager**.
3. Identify the offending module — it appears as:
   - **"Bad Target"** — bad manifest or otherwise unusable (incompatible/corrupt).
   - **"Out of Date"** — the installed version differs from the one in the local software database.
4. Select the module and choose a remediation action:

| Action | When to use |
|---|---|
| **Downgrade** | only when the known-good lower version is still in the local software database — with one jar file name for every version it usually is not (copying the new jar overwrites it), and an up/downgrade stops the station and reboots the host anyway. The kit default is ROLL-FORWARD to a pre-built revert build under a higher version (`BUILD-LOOP.md` §4.c / §6) `[ev: retro roll-forward-recovery Δ1]` |
| **Uninstall** | remove a module with no dependents; the station will boot without it |
| **Import + Re-Install** | install the correct build via a fresh JAR upload |
| **Rebuild Module Signatures** | repair the BLD1/BLD7 trust failure (signs the existing JAR against the station's current cert chain); **station must be not-running** |

5. Click **Commit** after selecting the action; the platform applies the change.
6. Restart the station.

**Critical gotcha — NEVER use the File Transfer Client for modules:** the Niagara File Transfer
Client copies raw bytes only; it does NOT apply runtime profiles or signing chains. A module
deployed this way bypasses the Software Manager's installation pipeline and will fail the station's
module-verification check on next boot, even if the JAR bytes are correct.
`[ev: corpus B1139]`

`[ev: retro module-hardening-reqexec-closed-deltas Δ7]`

---

---

## 10a · Removing a module from a station — checklist `[ev: retro doc-coverage-audit Δ19]`

Uninstalling a jar is a platform operation; what it does to the **station** is decided by whether the station file
still holds components of the module's types. Check first, remove second.

Sources: [CERT-doc] `niagara-help/versions/4.15.6.20/guides-clean/Platform/RemovingModulesFromARemotePlatform-2C318A1E.txt`,
`…/Platform/platDaemon-SoftwareManager.txt` and `…/Platform/platDaemon-ApplicationDirector.txt` (under
niagara-research; the Software Manager rules are tabled in `types/platform.md` § 2); corpus B754 (decode behaviour),
B1139 (Software Manager recovery), B633 (install mechanics), B1191 (save backups).

**What happens to components whose type is gone** `[ev: corpus B754 §754.5-754.6]`:

- At boot the station decodes `config.bog` against the installed modules. A child component whose type cannot be
  found is **skipped with its whole subtree**, with a warning; the station still boots. Links to and from the
  skipped components are gone with them, so a consumer that was fed by one now holds its last or default value
  `[INFER]`.
- The skipped subtree is absent from the running station, so **the next station save writes `config.bog` without
  it** `[INFER]`: the loss becomes permanent at that save, not at the uninstall. The earlier file survives as a
  rotated `config_backup_<yyMMdd_HHmm>.bog` beside `config.bog` only while the save rotation keeps it
  `[ev: corpus B1191 §1191.1]`.
- A different, fatal case: another **installed** module whose types need a class of the removed module (a shared
  enum or base type) fails to load those types, for every instance (`Missing class …`). The Software Manager guards
  the declared part of this: it refuses to uninstall a module that other installed modules depend on, unless the
  dependents are flagged for removal too. An undeclared class use is not caught.

**Order of steps:**

1. **Back up.** A station Backup `.dist` (§ 12) taken now is the only complete rollback: it holds the `.bog` and
   the module references. Keep a copy of the module jar as well: the platform keeps no rollback copy of a module jar (an
   install overwrites in place, with no backup) `[ev: corpus B633 §633.4]`.
2. **Look for leftover types in the station file** (next list). Any hit means the removal deletes station content.
3. **Remove or replace those components in the running station**, re-link their consumers, verify the plant
   behaviour, then save the station. Removing a component is an operator-visible change: do it with the integrator,
   not as a side effect of an uninstall.
4. **Put controlled equipment in manual.** An upgrade or downgrade stops the station (`types/platform.md` § 2); the
   guides do not say whether an uninstall does, so plan for a stop and a restart `[INFER]`.
5. **Software Manager** (Platform node): select the module, **Uninstall**; if a Cannot Uninstall Module window
   names dependents, either flag them too or stop here; then **Commit**. Check afterwards that no part of the module
   (`-rt`, `-ux`, `-wb`) is still listed as installed `[INFER]`. Module changes go through the Software Manager, never
   the File Transfer Client (§ 10).
6. **Application Director › Verify Software** before starting the station: Workbench parses the station's
   `config.bog` and the host's `platform.bog` for module references and reports any that is not installed. A
   reference to the removed module here means step 2 or 3 missed something: do not start and save.
7. **Start the station and read the output** for decode warnings (a skipped type is a warning, not an error) and for
   `Missing class` lines; check the consumers found in step 3.

**How to check a station file for leftover types** (any one; the first is the kit's):

- `toolbelt/bog-audit.sh <config.bog> --module <moduleName>`: CHECK1 lists the component count per named module, and
  the tool exits 3 with "no component of the named modules" when the file holds none, which is the answer wanted
  here. Run it on a copy of the saved file (save the station first: an unsaved running station is ahead of its file).
- In a running station, a BQL query per type of the module: `select slotPath from <module>:<Type>` over the station
  (`types/logic-authoring.md` § BQL from code — consumer cursor pattern). It sees unsaved components too, but one query per type.
- By hand: `config.bog` is a zip holding `file.xml`; a component's type is `t="<symbol>:<Type>"` and the symbol is
  bound to its module by an `m="<symbol>=<module>"` attribute `[ev: corpus B5 §5.2.3]`. A file with no
  `=<moduleName>"` binding holds no component of that module.
- Also look outside the component tree: Px files and palettes that name the module's widgets or types, `module://`
  ORDs to its resources, and other modules' `<dependency>` on it.

**Recovery, when a module was removed with components still in the station:**

| State | Recovery |
|---|---|
| removed, station **not saved** since (or not started) | reinstall the same module version with the Software Manager and restart: the file still holds the components and they decode again `[INFER]` |
| removed, station started and **saved** | stop the station; restore the newest `config_backup_*.bog` that predates the removal, or restore the Backup `.dist` of step 1; reinstall the module; start. Changes made after that backup are lost |
| station will not boot after the removal | § 10: the Software Manager works with the station down; reinstall the removed module, or the dependents' matching versions |
| no backup holds the components | they are rebuilt by hand from commissioning records; there is no other source |

`BModuleRemovalConverter` (§ 9) belongs to the AX→N4 migration tool; nothing in our sources runs it when a module is uninstalled
from an N4 station `[INFER]`.

---

## 11 · Firmware/file OTA via chunked Base64 action invocations [ev: retro honeywell-wb-rt-wb-deltas Δ5]

When an rt action can accept only small strings and you need to push a firmware image or large file from the WB to a device, split the file into 5 000-byte chunks, Base64-encode each chunk and send it as one action invocation. The shipped Honeywell HMI menu opens with an `initiateFileCopy` action, sends each chunk with `copyBinaryString`, aborts on any reply other than `"SUCCESS"`, and finishes with a separate `firmwareUpdateHMI` action; how the device side reassembles the chunks is not shown `[INFER]`. This avoids any single-payload size limit without a custom Fox file channel.

See `types/logic-authoring.md §Chunked Base64 transfer for firmware/file OTA` for the full WB + rt code recipe. `[ev: corpus B1080]`

---

## 12 · Station backup, provisioning and fleet `[ev: retro station-backup-before-deploy Δ2]`

Niagara uses "backup" for three different artifacts; name which one a procedure means. `[ev: corpus B39 §39.0]`

| Artifact | Contains | Restores onto | Use |
|---|---|---|---|
| Station copy (`.bog` via Station Copier) | station `.bog`, histories, alarms | any model; brings NO modules, NO OS | move a station between hosts |
| Backup `.dist` (Workbench Backup, `BBackupService`, or a provisioning backup step) | the station folders, the daemon, etc and platform settings, the keyring's exportable keys, the platform accounts and the exact version list of OS, runtime and modules; **no histories and no alarms** when made online (archive them; only an offline backup keeps them), no module jars, no OS, no machine key `[ev: corpus B1486 §1486.2]` `[ev: organized/backup/backup-rt/vineflower/javax/baja/backup/BBackupService.java:129-158]` | same platform family; restore checks module dependencies (§ 6 restore direction rule) | the pre-deploy station backup (`BUILD-LOOP.md` §6) |
| Clone backup (controller USB/clone) | everything incl. modules, JVM and OS image | identical hardware model only | disaster recovery |

**Per-station vs Supervisor.** Each station owns its `.bog`, its persisted operator values and its
local histories/alarms; a station-level backup is the only artifact that captures them. A Supervisor
adds fleet tooling, not a substitute: provisioning jobs run steps (backup, software install, …) for
each subordinate station and store each backup `.dist` under the Supervisor's per-station
provisioning data, and Supervisor replication (proxied points, imported histories, routed alarms,
schedules) gives the Supervisor its own copies, not a restorable image of the subordinate.
`[ev: corpus B39 §39.2]` `[ev: corpus B39 §39.6]`

**Restore runs through the platform daemon, not inside the station.** Install a Backup `.dist` with the Distribution
File Installer (platform view), `plat backupinstall` or a provisioning restore job, with the station stopped; the
installer needs every exact dependency the file lists, so the module jars the backup refers to must be installable at
restore time (keep the versioned jar archive of `BUILD-LOOP.md` §6). It also empties the directories the file marks
clean (`toolbelt/dist-manifest-report.sh` below lists them). The BackupService's own `restoreFiles` runs inside a
running station on its own host and needs a station and a daemon surrogate, so it cannot rebuild a bare host, and no
Workbench menu calls it. `[ev: corpus B1486 §1486.4]`
`[ev: organized/backup/backup-rt/vineflower/javax/baja/backup/BBackupService.java:322-346]`
`[ev: organized/backup/backup-rt/vineflower/javax/baja/backup/BBackupService.java:1648-1670]`
`[ev: organized/backup/backup-rt/vineflower/com/tridium/backup/BBackupChannel.java:131-148]`
`[ev: corpus B39 §39.1.4]` (the station-side call and its dependency check)

**The passwords in the `.bog` follow the file passphrase, not the old host.** The backup re-encrypts them under a key
from the system passphrase of the day it was made, and puts the keyring's exportable keys in the file; a restore opens
them with that passphrase (the installer asks when it differs from the target's) and re-seals them with the target's
own keyring. What does not come back: the machine key and the simple passphrase never enter the file, and a key
created non-exportable stays on the source host, so a file a module encrypted with its own non-exportable keyring key
does not open on another host `[INFER]`. Keep the passphrase with the file. After a Platform Account Recovery the
running station keeps opening with its keyring, and an old `.dist` still needs the old passphrase `[INFER]` (the native
step of the recovery was not read). On a Windows host the platform account natives are stubs, so the accounts
probably do not restore there `[INFER]`. Nothing here was rehearsed on a station.
`[ev: corpus B1486 §1486.5]`
`[ev: organized/backup/backup-rt/vineflower/javax/baja/backup/BBackupService.java:1044-1063]`
`[ev: organized/backup/backup-rt/vineflower/javax/baja/backup/BBackupService.java:1089-1103]`
`[ev: sources/decompiled/niagarad-ext/com/tridium/niagarad/servlet/FileServlet.java:299]`
`[ev: sources/decompiled/niagarad-ext/com/tridium/niagarad/servlet/FileServlet.java:1003-1010]`

**Save before the backup.** The BackupService never saves; it zips `config.bog` as it lies on disk. Take the file with
Backup Station, which saves first; a provisioning backup does not save first (its step asks the station channel with
`save=false`), so it holds the last saved `.bog`. `[ev: corpus B1486 §1486.3]`
`[ev: organized/provisioningNiagara/provisioningNiagara-wb/vineflower/javax/baja/provisioningNiagara/backup/BProvisioningBackupStep.java:103]`
`[ev: organized/backup/backup-rt/vineflower/com/tridium/backup/BFoxBackupJob.java:90]`

**JACE-9000: read the host id before a restore** if a microSD card was inserted, removed or replaced: the id and
the licence bound to it follow the card (`types/security.md` § 5.2). `[CERT-doc]`
`niagara-help/versions/4.15.6.20/guides-clean/J9BackupRestore/AboutHostID-4869323B.txt:7-13`.

**Read a backup `.dist` before a restore.** `toolbelt/dist-manifest-report.sh <file.dist> [--facts restore_facts.json]`
prints what the file's `META-INF/dist.xml` says, from the file alone: installable name (`backupdist`), host id, licence
mode, target OS, every exact dependency, the number of platform accounts (never a name or a hash), the directory rules
and the directories marked clean (the installer empties those first), the counts of `*.hdb`, `*.adb`, `.kr` and
`keystore` entries, and whether the passphrase validator is present (without the passphrase the file cannot be
installed). With `--facts` it lists each dependency the target does not meet, the file's version beside the target's,
and exits 1. It reads the entry list and that one entry only, extracts nothing, refuses an entry name with `..` or an
absolute path, and treats the file as untrusted input. The element and attribute names are code-derived
(`DistributionManifest.java`, `BundleManifest.java`, `BDependency.java`, `BBackupService.java`), not yet checked against
a real backup `.dist`; `--help` lists which were seen in real install-type `.dist` files and which were not.
`[ev: issue #1305]`

**Retention.** Provisioning backup jobs keep every `.dist` forever by default; set a retention
policy (by age or by number of runs) on the job prototype, or the Supervisor disk fills silently.
`[ev: corpus B39 §39.2.5]`

**Fleet install of a module jar.** A provisioning Install Software step installs a jar the Supervisor's
software database holds; when it holds several versions the step asks which one, and modules the jar depends on
that the database also holds are added for each host automatically. Platform fit stays the operator's job, and the
Supervisor needs the `provisioningNiagara` licence (guide `Provisioning/InstallingSoftwareByDraggingFromThe.txt:16-26` "The JobService automatically checks to see if the",
`Provisioning/ProvisioningTroubleshooting.txt:15` "A license for the provisioningNiagara feature is missing"). `[ev: corpus B1325 §1325.1 rows 8-9]`
`[ev: retro devguide415-r2-packaging-platform-signing Δ4]` (line cites re-read on 4.15.6.20; the block's `:36-46` is
past the end of the file) `[ev: retro r8-t9i-packaging Δ1]`

**Persisted ≠ saved.** A persisted slot reaches disk only on a station save, so a backup taken
before a save misses the live operator values; save the station before the backup.
`[ev: retro station-backup-before-deploy Δ2]`

---

## 13 · Release package `[ev: retro dashboard-deployment-profiles Δ7]`

A release handed to a site is a folder, not loose jars:

- **Name:** `<SITE>_<ModuleA>-<x.y.z>_<ModuleB>-<x.y.z>…` — the site and every module version it
  carries, so the folder name alone says what is inside.
- **`<package>/MANIFEST.md`:** module versions, operator-manual version, change summary since the previous
  package, and pointers to `SHA256SUMS.txt` (one line per jar and document) and `SOURCE.txt`
  (repository + commit each jar was built from).
- **Contents:** the signed jars, the revert build of `BUILD-LOOP.md` §4.c when one was prepared, and
  the rendered operator manual (§ 14).
- **Retention:** keep the last 3 packages locally; archive older ones in the client repository's
  releases, or delete them. Never keep dated copies inside the source tree.

---

## 14 · Client documentation deliverable `[ev: retro operator-manual-lockstep Δ2]`

The operator manual ships with the modules it describes:

- **Structure:** install, configuration, operation, alarms, troubleshooting.
- **Version stamp:** the manual's version equals the module `defaultModuleVersion` it documents.
- **One source, one render:** a single source format (HTML or Markdown) in the repository plus a
  rendered PDF; render with a headless Chrome/Chromium print-to-PDF of the source
  (`--headless --print-to-pdf=<out.pdf> <source.html>`), never by hand-editing the PDF.
- **No duplicates:** no `.bak` files or dated copies of the manual in the repository — history lives
  in version control.

---

**See also:** `build-verify.md` (signing gate, `verify-module.sh`, JACE vs Win Supervisor
verification modes), `types/structure.md` (module-include.xml, permission groups),
`types/logic-authoring.md` (started() lifecycle seam for migrations).
