#!/usr/bin/env bash
# fake-n4call.sh — a stand-in for go/bin/n4call in tests/live-write-check.bats: no station, no server.
# State lives in $FAKE_DIR: tree (one ORD a line), links (source, slot, target, slot; TAB separated),
# batches.jsonl (id, tool, args), rolled (ids), calls.log (one line per request), server.log (the server command
# line after "--" and the n4call flags, one line per run).
# Knobs: FAKE_FAIL_TOOL=<tool> (that tool's execution is a tool error), FAKE_NO_ROLLBACK=1 (n4_rollback answers
# verified but changes nothing), FAKE_REFUSE_ROLLBACK=<batch id> (rolling that batch back is a tool error),
# FAKE_VERDICT=<word> (the verdict of an executed write), FAKE_HANG_ROLLBACK=1 (a call that holds an n4_rollback never answers).
set -u
: "${FAKE_DIR:?}"
calls="" execute=0 destructive=0 flags=""
while [ $# -gt 0 ]; do
  case "$1" in
    --calls) calls="$2"; shift ;;
    --execute) execute=1; flags="$flags --execute" ;;
    --allow-destructive) destructive=1; flags="$flags --allow-destructive" ;;
    --) shift; break ;;
  esac
  shift
done
printf 'n4call%s -- %s\n' "$flags" "$*" >>"$FAKE_DIR/server.log"
[ -n "$calls" ] && [ -f "$calls" ] || { echo "fake n4call: no calls file" >&2; exit 2; }
if [ "$execute" -eq 1 ]; then # the real n4call refuses a destructive write that is not explicit, before the server starts
  if jq -e 'select(.tool == "n4_rollback") | (.execute != true)' "$calls" 2>/dev/null | grep -qx true || { [ "$destructive" -eq 0 ] && jq -e 'select(.tool == "n4_rollback")' "$calls" >/dev/null 2>&1; }; then
    echo "fake n4call: n4_rollback is destructive and needs --allow-destructive and its own execute: true" >&2; exit 2
  fi
fi
if [ "${FAKE_HANG_ROLLBACK:-}" = 1 ] && jq -e 'select(.tool == "n4_rollback")' "$calls" >/dev/null 2>&1; then exec sleep 30; fi # a hung station
touch "$FAKE_DIR/tree" "$FAKE_DIR/links" "$FAKE_DIR/batches.jsonl" "$FAKE_DIR/rolled"
emit() { jq -nc --arg t "$1" --arg p "$2" --argjson e "$3" --argjson r "$4" '{tool: $t, phase: $p, error: $e, result: $r}'; }
elapsed() { echo $((RANDOM % 90 + 5)); }
while IFS= read -r line; do
  tool="$(jq -r .tool <<<"$line")"; args="$(jq -c '.args // {}' <<<"$line")"; write="$(jq -r '.write // false' <<<"$line")"
  case "$tool" in
    n4_connect) emit "$tool" read false "$(jq -nc --arg s "$(jq -r .station <<<"$args")" '{station_name: $s}')"; echo "read n4_connect" >>"$FAKE_DIR/calls.log" ;;
    n4_list_links)
      ord="$(jq -r .ord <<<"$args")"
      res="$(awk -F'\t' -v o="$ord" 'index($3, o) == 1 {print}' "$FAKE_DIR/links" | jq -R -s -c --argjson ms "$(elapsed)" 'split("\n") | map(select(length > 0) | split("\t")) | {links: ., elapsed_ms: $ms}')"
      emit "$tool" read false "$res"; echo "read n4_list_links $ord" >>"$FAKE_DIR/calls.log" ;;
    n4_navigate)
      ord="$(jq -r .ord <<<"$args")"
      res="$(awk -v o="$ord/" 'index($0, o) == 1 { rest = substr($0, length(o) + 1); if (rest !~ /\//) print }' "$FAKE_DIR/tree" | jq -R -s -c --argjson ms "$(elapsed)" 'split("\n") | map(select(length > 0)) | {children: ., elapsed_ms: $ms}')"
      emit "$tool" read false "$res"; echo "read n4_navigate $ord" >>"$FAKE_DIR/calls.log" ;;
    *)
      [ "$write" = true ] || { emit "$tool" read true '"unknown tool"'; exit 1; }
      emit "$tool" dry_run false '{"dry_run": true, "confirmation_token": "tok"}'
      [ "$execute" -eq 1 ] || continue
      if [ "${FAKE_FAIL_TOOL:-}" = "$tool" ]; then emit "$tool" execute true '"the station refused"'; echo "execute-failed $tool" >>"$FAKE_DIR/calls.log"; exit 1; fi
      seq=$(($(cat "$FAKE_DIR/seq" 2>/dev/null || echo 0) + 1)); echo "$seq" >"$FAKE_DIR/seq"; id="B$seq"
      case "$tool" in
        n4_create_component)
          parent="$(jq -r .parent_ord <<<"$args")"; name="$(jq -r .name <<<"$args")"
          if [ "$parent" != "station:|slot:/" ] && ! grep -qxF "$parent" "$FAKE_DIR/tree"; then emit "$tool" execute true '"parent not found"'; exit 1; fi
          if grep -qxF "${parent%/}/$name" "$FAKE_DIR/tree"; then emit "$tool" execute true '"already exists"'; exit 1; fi
          echo "${parent%/}/$name" >>"$FAKE_DIR/tree" ;;
        n4_create_link)
          jq -r '.links[] | [.source_ord, .source_slot, .target_ord, .target_slot] | @tsv' <<<"$args" >>"$FAKE_DIR/links" ;;
        n4_set_slot) : ;;
        n4_rollback)
          b="$(jq -r .batch_id <<<"$args")"
          if [ "${FAKE_REFUSE_ROLLBACK:-}" = "$b" ]; then emit "$tool" execute true '"refused"'; exit 1; fi
          rec="$(jq -c --arg b "$b" 'select(.id == $b)' "$FAKE_DIR/batches.jsonl")"
          if [ -z "$rec" ] || grep -qx "$b" "$FAKE_DIR/rolled"; then emit "$tool" execute true '"unknown or already rolled back batch"'; exit 1; fi
          if [ "${FAKE_NO_ROLLBACK:-}" != 1 ]; then
            case "$(jq -r .tool <<<"$rec")" in
              n4_create_component)
                p="$(jq -r '.args.parent_ord' <<<"$rec")"; n="$(jq -r '.args.name' <<<"$rec")"; path="${p%/}/$n"
                if grep -q "^$path/" "$FAKE_DIR/tree"; then emit "$tool" execute true '"refused: later work under the component"'; exit 1; fi
                grep -vxF "$path" "$FAKE_DIR/tree" >"$FAKE_DIR/tree.new"; mv "$FAKE_DIR/tree.new" "$FAKE_DIR/tree" ;;
              n4_create_link)
                jq -r '.args.links[] | [.source_ord, .source_slot, .target_ord, .target_slot] | @tsv' <<<"$rec" | while IFS= read -r l; do
                  grep -vxF "$l" "$FAKE_DIR/links" >"$FAKE_DIR/links.new"; mv "$FAKE_DIR/links.new" "$FAKE_DIR/links"; done ;;
            esac
          fi
          echo "$b" >>"$FAKE_DIR/rolled" ;;
      esac
      jq -nc --arg id "$id" --arg t "$tool" --argjson a "$args" '{id: $id, tool: $t, args: $a}' >>"$FAKE_DIR/batches.jsonl"
      emit "$tool" execute false "$(jq -nc --arg id "$id" --arg v "${FAKE_VERDICT:-verified}" '{batch_id: $id, verdict: $v}')"
      echo "execute $tool $id${b:+ of $b}" >>"$FAKE_DIR/calls.log"; b="" ;;
  esac
done <"$calls"
exit 0
