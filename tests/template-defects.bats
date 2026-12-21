#!/usr/bin/env bats
# template-defects.bats — defects of the kit's templates and fixtures that no test shipped with them can see (the
# station adapters and the bajaux widget are not compiled by a pure test). The others are pinned beside their code:
# ModuleAExportTest, the MinimalDash session spec, *DispatchTest/*RouteTest, SeriesBuilderTest, the chart spec and
# run-pure-test.bats.

setup() {
  KIT="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit"
}

# true when file $1 streams, and sets the type from the path before its first getOutputStream().
typed_before_streaming() {
  awk '/setContentType\([A-Za-z]+\.contentType\(path\)\)/ { typed = NR }
       /getOutputStream\(\)/ { if (!typed) exit 1; streamed = 1 }
       END { exit !(typed && streamed) }' "$1"
}

@test "P4: both asset servlets set the type from the file extension before they stream the file" {
  typed_before_streaming "$KIT/templates/history-chart/ModuleA-ux/src/com/example/ModuleA/ux/route/BModuleAHistoryServlet.java"
  typed_before_streaming "$KIT/fixtures/MinimalDash/MinimalDash/MinimalDash-ux/src/com/angeles/MinimalDash/ux/route/BMinimalDashServlet.java"
}

@test "P5: the worker writes its own read-only lastResult without the submitter's Context, and says why" {
  local src="$KIT/templates/background-worker/ModuleA-rt/src/com/example/ModuleA/BModuleAWorker.java"
  # an operator may invoke submit, but a set carrying their Context needs adminWrite on a slot with no OPERATOR flag
  run grep -E 'set\(lastResult,.*, *cx\);' "$src"
  [ "$status" -eq 1 ] || { echo "$output"; false; }
  grep -B1 'set(lastResult,' "$src" | grep -q '// null-context-ok: '
  grep -q 'new Invocation(this, action, arg, cx)' "$src"
  run "$KIT/toolbelt/lint-null-context-write.sh" "${src%/com/*}"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" != *WARN* && "$output" != *FAIL* ]] || { echo "$output"; false; }
}

@test "P7: the field editor honours read-only and disabled, before and after a load" {
  command -v node >/dev/null 2>&1 || { echo "no node on PATH (the CI bats job installs node)"; false; }
  run node - "$KIT/templates/field-editor/FieldEditor.js" <<'JS'
const assert = require('node:assert/strict');
let Editor;
global.define = (deps, factory) => { Editor = factory(class { setModified() {} }); };
require(process.argv[2]);
const input = { addEventListener() {} };
const editor = new Editor();
editor.doInitialize([{ ownerDocument: { createElement: () => input }, appendChild() {} }]);
const state = () => [input.disabled, !!input.readOnly];
editor.doReadonly(true);
editor.doEnabled(false);
editor.doEnabled(true);
assert.deepEqual(state(), [true, true], 'nothing is loaded yet');
editor.doLoad('Pump');
assert.deepEqual(state(), [false, true], 'a read-only editor after a load');
editor.doReadonly(false);
editor.doEnabled(false);
editor.doLoad('Fan');
assert.deepEqual(state(), [true, false], 'a disabled editor after a load');
editor.doEnabled(true);
assert.deepEqual(state(), [false, false], 'enabled and writable again');
console.log('field editor: ok');
JS
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *"field editor: ok"* ]]
}

@test "P8: the library wrapper reads a JSON null member as null (gson from the gradle cache)" {
  if ! find "$HOME/.gradle/" -name 'gson-2.10.1.jar' 2>/dev/null | grep -q .; then
    skip "gson-2.10.1.jar is not in ~/.gradle: run one gradle build of a third-party module to fetch it"
  fi
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" --all "$KIT/templates/library-module/ModuleA-rt"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *"run-pure-test: 1 classes, 3 tests, 0 failures"* ]]
}
