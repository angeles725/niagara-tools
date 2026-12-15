### Added — stub-gen and stub-compile: templates, fixtures and guide snippets compile against signature-only stubs (#1571)

- `stub-gen --install <niagara-dir>` reads the class files of `modules/*.jar` (and the Tridium jars of `bin/ext`) and
  writes signature-only Java stubs (public and protected signatures, constants, annotations; every body throws) into
  `~/.cache/niagara-tools/stubs/<version>/`. Never committed: Tridium's code is not redistributable.
- `stub-compile` compiles every template and fixture Java source and every ```` ```java ```` fence of `types/*.md` with
  `javac --release 8` against them. A fence tagged `java-pseudo` (or starting `// pseudo`) is skipped and counted.
- `build-n4-module-kit/stub-compile-baseline.txt` lists what fails today, with the reasons; a new failure, or a new
  error in a baselined unit, fails the gate. Exit 3 is "stubs not available, run stub-gen": never a pass.
- `ci-local --changed` runs the gate (`scripts/lib/ci-local-stubs.sh`) when a template, fixture, guide or the baseline
  changes; without stubs it prints an `unchecked skip:` line, and `KIT_REQUIRE_STUBS=1` makes that a failure.
- build-verify.md § Compile against stubs documents the tools, the baseline and the pseudo tag.
