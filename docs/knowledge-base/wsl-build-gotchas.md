# WSL Build Gotchas — Niagara N4 from WSL2

Confirmed anti-patterns when running Niagara N4 gradle builds from WSL2.
Sourced from production build sessions (chihuahua project, 2026-05+).

---

## Card 1: Mandatory `-P` overrides for WSL builds

The checked-in `gradle.properties` is configured for Windows paths.
WSL builds MUST override three properties:

```bash
./gradlew \
  -Pniagara_home=/mnt/c/Niagara/iC-Niagara-4.13.2.18 \
  "-Pniagara_user_home=/mnt/c/Users/equipo/Niagara4.13/iSMA CONTROLLI" \
  -Porg.gradle.java.installations.paths=/usr/lib/jvm/java-8-openjdk-amd64 \
  :chihuahua-rt:clean :chihuahua-rt:jar
```

**Chihuahua values** (reference — copy-paste-adjust for your module):
| Property | Value |
|---|---|
| `niagara_home` | `/mnt/c/Niagara/iC-Niagara-4.13.2.18` |
| `niagara_user_home` | `"/mnt/c/Users/equipo/Niagara4.13/iSMA CONTROLLI"` (quoted — has spaces) |
| `org.gradle.java.installations.paths` | `/usr/lib/jvm/java-8-openjdk-amd64` |

**Generic template**:
```bash
./gradlew \
  -Pniagara_home=/mnt/c/Niagara/<niagara-version> \
  "-Pniagara_user_home=/mnt/c/Users/<username>/Niagara<version>/<vendor-dir>" \
  -Porg.gradle.java.installations.paths=<linux-jdk8-path> \
  :<module>-rt:clean :<module>-rt:jar
```

**Without these**: build fails with `Plugin com.tridium.settings.multi-project not found`
(missing niagara_home) or `URISyntaxException` (Windows path in JDK property).

---

## Card 2: `chmod +x gradlew` is required after cloning on NTFS

**Symptom**: `./gradlew` → `permission denied: ./gradlew`

**Cause**: NTFS (Windows filesystem) does not store POSIX execute bits. When a
repository is cloned into a `/mnt/c/...` directory, git cannot set the exec bit.
The file exists but is not executable.

**Fix**:
```bash
chmod +x gradlew
```

Run this once after cloning. If the repo lives in a WSL-native filesystem
(`/home/...`) the bit is preserved by git and this is not needed.

---

## Card 3: gradlew path one-too-deep anti-pattern

**Symptom**: `./gradlew: command not found` even though the file exists.

**Cause**: Niagara module repos have a nested structure. The `gradlew` script
is in the **module root**, not in a sub-module subdirectory:

```
chihuahua/          ← gradlew lives here (module root)
├── gradlew
├── chihuahua-rt/   ← NOT here
└── chihuahua-ux/   ← NOT here
```

Doing `cd chihuahua/chihuahua-rt && ./gradlew` fails because `gradlew`
does not exist inside `chihuahua-rt/`.

**Fix**: Always `cd` to the module root (one level up from the subprojects):
```bash
cd /home/cristian/modulos_niagara_n4/Cliente/Honeywell/MX60/chihuahua
./gradlew :chihuahua-rt:jar
```

---

## Card 4: Slotomatic runs fine from WSL — the Windows-only claim is a myth

**Symptom**: Docs or comments say "Slot-O-Matic requires Windows" or
"cannot run slotomatic from WSL".

**Reality**: Slotomatic runs fine from WSL2 with the same three `-P` overrides
as any other gradle task. Confirmed in production (chihuahua, 2026-05-13):

```bash
cd /path/to/chihuahua
NIAGARA_HOME=/mnt/c/Niagara/iC-Niagara-4.13.2.18 \
./gradlew \
  -Pniagara_home=/mnt/c/Niagara/iC-Niagara-4.13.2.18 \
  "-Pniagara_user_home=/mnt/c/Users/equipo/Niagara4.13/iSMA CONTROLLI" \
  -Porg.gradle.java.installations.paths=/usr/lib/jvm/java-8-openjdk-amd64 \
  :chihuahua-rt:slotomatic
```

Warnings `srcTest/*.java: Cannot transform a class with no metadata` are benign
(test classes have no slotomatic metadata — expected).

The Windows-only comment in `build-and-deploy.ps1` is obsolete.
See `docs/knowledge-base/slotomatic.md` for full slotomatic workflow.

---

## Card 5: A killed build leaves a gradle cache lock or a damaged checksum file

**Symptom**: after a build was killed (Ctrl-C twice, a closed terminal, a timeout wrapper, or the kit's own
interrupt handling: `build.sh` passes SIGINT/SIGTERM on, waits 10 s for gradle, then ends it with SIGKILL) the next build fails
before compiling anything with a message about the cache, not about the module. Gradle prints, in its own words
(not reproduced by the kit; the wording differs between gradle versions):

- `Timeout waiting to lock <cache name> (<GRADLE_USER_HOME>/caches/<version>/<dir>). It is currently in use by another Gradle instance.`
- `Could not read ... checksums ...` or `Could not read workspace metadata from <GRADLE_USER_HOME>/caches/...`, on a file under `caches/modules-2/` or `caches/<version>/`.

`build.sh` has no pattern for these, so the failure is reported as the generic gradle failure (exit 30).

**Cause**: a hard kill during a dependency or cache write leaves a lock held by a process that no longer exists, or a
half-written checksum/metadata file. `GRADLE_USER_HOME` defaults to `~/.gradle`.

**Recovery** (two commands, nothing else):

```bash
./gradlew --stop        # from the gradle root: ends the daemons that may still hold the lock
ls -l "${GRADLE_USER_HOME:-$HOME/.gradle}"/caches/<version>/<dir>/   # find the single file the message names
rm "<the one lock or checksum file the message names>"
```

Check with `ps` that no `java` process of gradle is left before deleting a lock (a live daemon owns its lock).
Delete only the file the message names: a `*.lock` under `caches/<version>/` or the named checksum/metadata file,
never the cache directory, `modules-2` or `caches/<version>` as a whole (that forces every dependency to be
fetched again, and the Tridium plugins are not on the public portal; they come from `<niagara_home>/etc/m2`). Then
run the build again.

**Not done by the kit yet**: a classified exit text that names the cache path, and a longer SIGTERM wait before the
SIGKILL (issue #1494).

---

← Back to [GOTCHAS index](../GOTCHAS.md)
