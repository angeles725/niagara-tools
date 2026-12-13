#!/usr/bin/env bats
# mstp-rotation.bats — toolbelt/mstp-rotation.sh prints the idle token rotation of an MS/TP trunk and what follows from it, every figure labelled
# "derived, not measured" (issue #1293; block 1483 §1483.5). The expected values are the rows of that block's table.

setup() {
  S="$(cd "$BATS_TEST_DIRNAME/.." && pwd)/build-n4-module-kit/toolbelt/mstp-rotation.sh"
}

@test "MR1: 9600 baud, 30 masters: 430 ms and 2.3 tokens per second" {
  run "$S" --baud 9600 --masters 30
  [ "$status" -eq 0 ]
  [[ "$output" == *"idle rotation (30 masters, 9600 baud): 430 ms"* ]]
  [[ "$output" == *"tokens per second at idle: 2.3"* ]]
}

@test "MR2: 76800 baud, 30 masters: 91 ms and 11.0 tokens per second" {
  run "$S" --baud 76800 --masters 30
  [ "$status" -eq 0 ]
  [[ "$output" == *"idle rotation (30 masters, 76800 baud): 91 ms"* ]]
  [[ "$output" == *"tokens per second at idle: 11.0"* ]]
}

@test "MR3: the dead-neighbour recovery is 0.62 s at 9600 and 0.46 s at 76800 (20 addresses scanned); --usage-timeout 85 raises it" {
  run "$S" --baud 9600 --masters 30
  [[ "$output" == *"dead neighbour (2 retries and 20 addresses scanned, usage timeout 20 ms): 623 ms (0.62 s)"* ]]
  run "$S" --baud 76800 --masters 30
  [[ "$output" == *"usage timeout 20 ms): 463 ms (0.46 s)"* ]]
  run "$S" --baud 9600 --masters 30 --usage-timeout 85
  [[ "$output" == *"usage timeout 85 ms): 2053 ms (2.05 s)"* ]]
}

@test "MR4: the station hold, the missed Poll For Master and the poll-list ceilings follow the block's table" {
  run "$S" --baud 9600 --masters 30
  [[ "$output" == *"station hold, 2 frames of 70 bytes + 10 ms throttle: 166 ms"* ]]
  [[ "$output" == *"station hold at Max Info Frames 20, frames of 70 bytes: 1658 ms"* ]]
  [[ "$output" == *"one missed Poll For Master (token frame + usage timeout 20 ms): 28 ms"* ]]
  [[ "$output" == *"poll lists per 5 s cycle at 75 % busy, 2 threads: 17"* ]]
  [[ "$output" == *"poll lists per 1 s cycle (fast bucket): 3"* ]]
  run "$S" --baud 76800 --masters 30 --frame-bytes 511 --max-info-frames 10
  [[ "$output" == *"station hold at Max Info Frames 10, frames of 511 bytes: 765 ms"* ]]
  [[ "$output" == *"poll lists per 5 s cycle at 75 % busy, 2 threads: 82"* ]]
  [[ "$output" == *"poll lists per 1 s cycle (fast bucket): 16"* ]]
}

@test "MR5: every printed figure line says it is derived and not measured" {
  run "$S" --baud 19200 --masters 12
  [ "$status" -eq 0 ]
  [ "${#lines[@]}" -ge 7 ]
  for l in "${lines[@]}"; do
    [[ "$l" == *"[derived, not measured]" ]]
  done
}

@test "MR6: an unsupported baud, a bad count or an unknown option exits 2 with the usage line" {
  for a in "--baud 14400 --masters 30" "--baud 9600" "--masters 30" "--baud 9600 --masters 0" "--baud 9600 --masters 129" \
           "--baud 9600 --masters 30 --usage-timeout 50" "--baud 9600 --masters 30 --bogus" "--baud 9600 --masters 30 --max-info-frames 0"; do
    run "$S" $a
    [ "$status" -eq 2 ]
    [[ "$output" == *"usage: mstp-rotation.sh --baud B --masters N"* ]]
  done
}
