#!/usr/bin/env bats
# scaffold-module --type background-worker (issue #1549): the emitted tree, its lints, its doctrine and the pure tests of its queue.
# A missing JUnit jar is a failure here, never a skip. Shared setup (the Go binary, KIT, SC, OUT): tests/lib/scaffold-setup.bash.

load lib/scaffold-setup

# usage_types <usage text>: the --type names of the scaffold's own usage (the scaffold run with no arguments),
# one per line, so no test lists them by hand: a new type is the Go table's one row (go/internal/scaffoldmodule/types.go).
usage_types() { sed -n 's/.*\[--type <\([^>]*\)>\].*/\1/p' <<<"$1" | tr '|' '\n'; }

_emit() { run "$SC" Acme "$OUT" --type background-worker --vendor Example; [ "$status" -eq 0 ]; }

@test "BW1: --type background-worker emits the worker, its queue, the queue's test and the permission request, with no fixture name left" {
  # Named mutation: drop BModuleAWorker from templates/background-worker/ModuleA-rt/module-include.xml -> the worker has no type.
  _emit
  M="$OUT/Acme/Acme"
  P="$M/Acme-rt/src/com/example/Acme"
  for f in "$P/BAcmeWorker.java" "$P/model/BoundedWorkQueue.java" \
           "$M/Acme-rt/srcTest/test/com/example/Acme/model/BoundedWorkQueueTest.java" \
           "$M/Acme-rt/module.palette" "$M/Acme-rt/module.lexicon" "$M/Acme-rt/module-permissions.xml" "$M/MODULE-MAP.md"; do
    [ -f "$f" ] || { echo "missing: $f"; false; }
  done
  n=0
  while IFS= read -r cls; do
    n=$((n+1))
    [ -f "$M/Acme-rt/src/${cls//.//}.java" ] || { echo "no source for $cls"; false; }
  done < <(grep -o 'class="[^"]*"' "$M/Acme-rt/module-include.xml" | sed 's/class="//; s/"$//')
  [ "$n" -eq 1 ]
  run grep -c '^type:' "$M/MODULE-MAP.md"
  [ "$output" -eq 0 ]
  run grep -rIl -e MinimalLibrary -e Angeles -e angeles -e ModuleA "$OUT/Acme"
  [ "$status" -eq 1 ]
}

@test "BW2: the emitted tree passes report-module --lint-only with zero FAIL and zero WARN, with and without --with-doc (TC-REP1 for this type)" {
  # Mutation: BW2 -- a worker concern with no existing srcTest path in its Tests cell FAILs lint-module-map (MM5).
  _emit
  run "$KIT/toolbelt/report-module.sh" --lint-only "$OUT/Acme/Acme"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *" · 0 FAIL · 0 WARN · "*"->  CLEAN"* ]] || { echo "$output"; false; }
  run "$SC" Doc "$OUT" --type background-worker --vendor Example --with-doc
  [ "$status" -eq 0 ]
  run "$KIT/toolbelt/report-module.sh" --lint-only "$OUT/Doc/Doc"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *" · 0 FAIL · 0 WARN · "*"->  CLEAN"* ]] || { echo "$output"; false; }
}

@test "BW3: the emitted worker has no WARN under lint-unbounded-thread --strict and lint-unbounded-queue --strict" {
  # Mutation: BW3 -- a new Thread(...) in BModuleAWorker.java WARNs lint-unbounded-thread.
  _emit
  for l in lint-unbounded-thread lint-unbounded-queue; do
    run "$KIT/toolbelt/$l.sh" --strict "$OUT/Acme/Acme/Acme-rt/src"
    [ "$status" -eq 0 ] || { echo "$l: $output"; false; }
    [ -z "$output" ] || { echo "$l: $output"; false; }
  done
}

@test "BW4: the worker keeps the contract: a bounded queue, an Invocation that carries its Context, a clean stop, counters" {
  # Named mutation: delete closing.close() from stopped() -> the queued items stay in the heap after a stop.
  _emit
  w="$OUT/Acme/Acme/Acme-rt/src/com/example/Acme/BAcmeWorker.java"
  grep -q 'extends BWorker' "$w"
  grep -q 'public Worker getWorker()' "$w"
  grep -q 'new BoundedWorkQueue<Runnable>(Math.max(1, getCapacity()))' "$w"
  grep -q 'new Invocation(this, action, arg, cx)' "$w"
  grep -q 'flags = Flags.ASYNC | Flags.OPERATOR' "$w"
  grep -q 'public void doSubmit(BString payload, Context cx)' "$w"
  grep -q 'closing.close()' "$w"
  # the worker exists before super.started() reads getWorker(), and stopped() stops the thread before it closes the queue
  [ "$(grep -n '^    worker = new Worker' "$w" | cut -d: -f1)" -lt "$(grep -n '^    super.started();' "$w" | cut -d: -f1)" ]
  [ "$(grep -n '^    super.stopped();' "$w" | cut -d: -f1)" -lt "$(grep -n 'closing.close()' "$w" | cut -d: -f1)" ]
  for slot in capacity queued dropped processed lastResult; do
    grep -q "name = \"$slot\"" "$w" || { echo "no slot $slot"; false; }
    grep -q "^$slot=" "$OUT/Acme/Acme/Acme-rt/module.lexicon" || { echo "no lexicon key $slot"; false; }
  done
  # BWorker has no post/postAsync of its own; the hand-off is the action's post() override, never a postAsync call
  run grep -nE 'postAsync\(|new Thread\(|Executors\.' "$w"
  [ "$status" -eq 1 ]
  grep -q '<name>MANAGE_EXECUTION</name>' "$OUT/Acme/Acme/Acme-rt/module-permissions.xml"
}

@test "BW5: the queue's pure test passes on the emitted tree: the bound, the drop count, close, the waits" {
  # Named mutation: items.size() > capacity in BoundedWorkQueue.offer -> the bound lets one item too many in and two tests fail.
  _emit
  find "$HOME/.gradle" -name 'junit-4.13.2.jar' 2>/dev/null | grep -q . || { echo "junit-4.13.2.jar not in ~/.gradle: run one gradle build to fetch it"; false; }
  unset NIAGARA_HOME
  run "$KIT/toolbelt/run-pure-test.sh" --scratch "$BATS_TEST_TMPDIR" "$OUT/Acme/Acme/Acme-rt" com.example.Acme.model.BoundedWorkQueueTest
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == *"OK (9 tests)"* ]]
}

@test "BW6: the template's own sources compile as Java 8 without Baja (the queue and its test)" {
  # Named mutation: a `var` or a List.of in BoundedWorkQueue.java -> javac --release 8 refuses it.
  command -v javac >/dev/null || { echo "javac is not on PATH"; false; }
  find "$HOME/.gradle" -name 'junit-4.13.2.jar' 2>/dev/null | grep -q . || { echo "junit-4.13.2.jar not in ~/.gradle"; false; }
  junit="$(find "$HOME/.gradle" -name 'junit-4.13.2.jar' 2>/dev/null | sort | head -n 1)"
  T="$KIT/templates/background-worker/ModuleA-rt"
  # --release 8 (JDK 9+) also refuses newer JDK APIs; a JDK 8 javac (CI) lacks the flag and is Java 8 already.
  rel=(--release 8); javac --release 8 -version >/dev/null 2>&1 || rel=(-source 8 -target 8)
  mkdir -p "$BATS_TEST_TMPDIR/cls"   # a JDK 8 javac does not create the -d directory (JDK 9+ does)
  run javac "${rel[@]}" -proc:none -Xlint:all,-options -cp "$junit" -d "$BATS_TEST_TMPDIR/cls" \
    "$T/src/com/example/ModuleA/model/BoundedWorkQueue.java" "$T/srcTest/test/com/example/ModuleA/model/BoundedWorkQueueTest.java"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" != *"warning:"* ]] || { echo "$output"; false; }
}

@test "BW7: the lint index cites the official documentation for lint-unbounded-thread, and the guide names the worker, job and timer choice" {
  # Mutation: BW7 -- moving the [CERT-doc] line more than 6 lines from the lint's name leaves the Doc cell empty.
  run bash "$KIT/toolbelt/kit-state.sh" lint-index
  [ "$status" -eq 0 ]
  row="$(grep -F "| \`toolbelt/lint-unbounded-thread.sh\`" <<<"$output")"
  [ -n "$row" ]
  doc="$(awk -F'|' '{ d=$(NF-1); gsub(/^ +| +$/, "", d); print d }' <<<"$row")"
  [ "$doc" != "—" ]
  [ -n "$doc" ]
  g="$KIT/types/background-worker.md"
  grep -q '^## 1 · A worker, a job or a timer' "$g"
  grep -q 'Clock.schedule' "$g"
  grep -q 'BSimpleJob' "$g"
  grep -q 'BThreadPoolWorker' "$g"
}

@test "BW8: the usage and the unknown-type message name the new type" {
  local types prose
  run "$SC"
  [ "$status" -eq 2 ]
  types="$(usage_types "$output")"
  grep -qxF background-worker <<<"$types"
  # the unknown-type message names the same types, as prose: "a, b or c"
  prose="$(awk '{ a[NR] = $0 } END { for (i = 1; i < NR; i++) s = s (i > 1 ? ", " : "") a[i]; print s " or " a[NR] }' <<<"$types")"
  run "$SC" Acme "$OUT" --type nope --vendor Example
  [ "$status" -eq 2 ]
  [[ "$output" == *"(must be $prose)"* ]]
}
