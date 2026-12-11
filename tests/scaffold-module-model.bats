#!/usr/bin/env bats
# scaffold-module: the single-device render page a dashboard module ships (issue #1408; types/dashboard.md § 3D
# device models). Shared setup (the Go binary, KIT, SC, OUT): tests/lib/scaffold-setup.bash.

load lib/scaffold-setup

# model_scaffold <type>: scaffold ColdBox (vendor Acme) of <type>; UX is its -ux part directory.
model_scaffold() {
  run "$SC" ColdBox "$OUT/$1" --type "$1" --vendor Acme
  [ "$status" -eq 0 ]
  UX="$OUT/$1/ColdBox/ColdBox/ColdBox-ux"
  RC="$UX/src/rc"
}

@test "TC-MD1: --type dashboard emits model.html, the device skeleton and its node spec in -ux; no other type does" {
  # Named mutation: delete model.html from the MinimalDash fixture -> the first check fails.
  model_scaffold dashboard
  [ -f "$RC/model.html" ]
  for f in index.js textures.js model-view.js model-main.js; do
    [ -f "$RC/js/devices/$f" ] || { echo "missing js/devices/$f"; false; }
  done
  [ -f "$UX/srcTest/rc/spec/ColdBoxDevicesSpec.js" ]
  for t in logic driver library; do
    run "$SC" ColdBox "$OUT/$t" --type "$t" --vendor Acme
    [ "$status" -eq 0 ]
    run find "$OUT/$t" \( -name 'model.html' -o -path '*/js/devices' \)
    [ -z "$output" ] || { echo "$t: $output"; false; }
  done
}

@test "TC-MD2: model.html reads ?device=<id>, loads the vendored three.js global and the device files with ?v=, and shows a front and a three-quarter view on a neutral background" {
  model_scaffold dashboard
  H="$RC/model.html"
  grep -q '<meta name="viewport" content="width=device-width' "$H"
  grep -q 'src="vendor/three.min.js?v=1.0.0"' "$H"
  for f in textures index model-view model-main; do
    grep -q "src=\"js/devices/$f.js?v=1.0.0\"" "$H" || { echo "model.html does not load $f.js"; false; }
  done
  V="$RC/js/devices/model-view.js"
  grep -q "param(win.location.search, 'device')" "$V"
  grep -q "'front'" "$V"
  grep -q "'three-quarter'" "$V"
  grep -q 'BACKGROUND = 0xe6e8eb' "$V"
  grep -q 'setClearColor(BACKGROUND)' "$V"
}

@test "TC-MD3: the skeleton device follows the contract { id, kind, root, apply, update } and the origin/front rule" {
  model_scaffold dashboard
  D="$RC/js/devices/index.js"
  for k in 'id:' 'kind:' 'root:' 'apply:' 'update:'; do grep -q "$k" "$D" || { echo "no $k"; false; }; done
  grep -q 'centre of the back face' "$D"
  grep -q 'front = local +Z' "$D"
  # a third-party model records its source and variant (types/dashboard.md § 3D device models)
  grep -q 'source:' "$D"
  grep -q 'variant:' "$D"
}

@test "TC-MD4: textures return null without a DOM and the node spec passes, so models stay node-testable (SKIP without node)" {
  model_scaffold dashboard
  command -v node >/dev/null 2>&1 || skip "no node on PATH"
  run node "$UX/srcTest/rc/spec/ColdBoxDevicesSpec.js"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [[ "$output" == "devices: 1 device(s) OK" ]]
  grep -q 'hasDom' "$RC/js/devices/textures.js"
  run node -e "var T = require('$RC/js/devices/textures.js'); process.exit(T.label({}, 'x') === null ? 0 : 1)"
  [ "$status" -eq 0 ]
}

@test "TC-MD5: the node spec fails when a device breaks the contract (SKIP without node)" {
  # Named mutation: a device without update() -> the spec exits 1 naming it.
  model_scaffold dashboard
  command -v node >/dev/null 2>&1 || skip "no node on PATH"
  D="$RC/js/devices/index.js"
  sed 's/update: function/noUpdate: function/' "$D" > "$D.new"
  mv "$D.new" "$D"
  run node "$UX/srcTest/rc/spec/ColdBoxDevicesSpec.js"
  [ "$status" -eq 1 ]
  [[ "$output" == *"no update(dt, t)"* ]]
}

@test "TC-MD6: the module map lists every device file and its spec, so lint-module-map stays silent (0 FAIL, 0 WARN)" {
  model_scaffold dashboard
  M="$OUT/dashboard/ColdBox/ColdBox/MODULE-MAP.md"
  grep -q '^| device-models | ux |' "$M"
  for f in src/rc/model.html src/rc/js/devices/index.js src/rc/js/devices/textures.js src/rc/js/devices/model-view.js \
           src/rc/js/devices/model-main.js srcTest/rc/spec/ColdBoxDevicesSpec.js; do
    grep -q "ColdBox-ux/$f" "$M" || { echo "not in the map: $f"; false; }
  done
  run "$KIT/toolbelt/lint-module-map.sh" "$OUT/dashboard/ColdBox/ColdBox"
  [ "$status" -eq 0 ] || { echo "$output"; false; }
  [ -z "$output" ] || { echo "$output"; false; }
}

@test "TC-MD7: the emitted device files carry the module's name, no fixture name and no template token" {
  model_scaffold dashboard
  grep -q 'ColdBoxDevices' "$RC/js/devices/index.js"
  run grep -rIlE 'ModuleA|MinimalDash|minimaldash|com\.example|@[A-Z_]+@|Angeles' "$RC/model.html" "$RC/js/devices" "$UX/srcTest/rc/spec/ColdBoxDevicesSpec.js"
  [ "$status" -eq 1 ] || { echo "$output"; false; }
}
