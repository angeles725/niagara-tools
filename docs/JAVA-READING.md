# Find Java members to read (NEXT)

Use a JDK 17+ with Java 8 source support in the [isolated lab](../n4-platform/docs/ISOLATION-POLICY.md):

```sh
java -XX:-UsePerfData -Djava.io.tmpdir="$TMPDIR" scripts/JavaReading.java views.tsv
```

Use the [JavaQuality manifest](JAVA-QUALITY.md): UTF-8, no header, tab-separated label,
key and at least two UTF-8 `.java` paths, absolute or relative to the manifest. Use stationary
regular files without symlinks. Input errors exit 2 without TSV. Exit 0 includes flagged rows.

Stdout is UTF-8 TSV: `label key view kind owner signature start end status path` (tabs).
Views start at 1. Paths keep their manifest spelling. Lines are inclusive, starting at 1.
For each top-level type, in source order, find public methods (including implicit interface
methods), public constructors, static blocks numbered within the type, and public fields
spelled Property, Action or Topic, simple or qualified with `javax.baja.sys`. No type resolution:
compare owner, kind, return and parameter types manually. Varargs appear as arrays.
Annotations, parameter names and bodies are omitted. Block ordinals are not stable identities.

Status, highest priority first:
- `syntax`: Java 8 parser error positioned in this member.
- `failed`: failure marker or likely single-throw stub. `flow`: control-flow warning.
- `declaration`: no body or field initializer. Otherwise `candidate`: worth reading, not verified.

Marker searches include literals and preceding gaps; trailing comments may attach to the next
member. Recovery can omit or misplace declarations. Errors outside members are not indexed;
use JavaQuality for whole files. Only `JavacTask.parse()` runs, with processing disabled.
Inputs are not executed or changed. Parsing batches hold at most 128 views; the index stays
in memory until every input has been read. Keep paths and signatures private.

## Avoid matching the wrong component

Start with `META-INF/module.xml` of the exact artifact. Resolve the type against a pinned
Niagara Help version, then use the fully qualified class and verify the returned JAR:

```sh
nh --niagara-version "$version" type "$module:$type" --json
nh --niagara-version "$version" slots "$qualified_class" --json
```

Require matching package, class, module and version before using slot metadata. Field-only
records show names, not defaults or runtime behavior. Keep unavailable indexes separate
from zero matches. For navigation, compare against the `owner` column, not just the basename.

In the [paired sample](JAVA-QUALITY-BASELINE.md), 53 short names referred to multiple qualified
classes. The pinned type index matched 1,557 XML registrations. Of 180 unresolved files,
135 had matching type registrations and 837 declared slot names matched public fields.
For the remaining 45 files no direct registration was matched; that alone is not a failure.

To count reading candidates, group by artifact path, qualified owner, kind and full printed
signature. Keep only unambiguous reference methods, separate declarations without bodies,
and accept an alternative only when its exact signature matches a flagged current method.
For the 180 unresolved files this yielded 3,907 current candidates, 615 alternatives,
151 still flagged and 20 declarations. These are locations to inspect, not a reconstructed
program. Do not splice methods or match static blocks by ordinal across views.

Among the 151 remaining method flags, 126 were flow warnings, 20 were parser errors and
5 were failure or stub markers. Static initializers are counted separately.
