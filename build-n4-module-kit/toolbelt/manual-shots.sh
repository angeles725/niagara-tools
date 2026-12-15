#!/usr/bin/env bash
# manual-shots.sh — produce an operator manual's screenshots from one spec file, headless, no hand-taken shots (issue #1374).
#
# The manual's pages and states live in ONE file beside the module (types/dashboard.md § Module packaging); this
# script walks it and takes each shot with toolbelt/preview-shot.sh (its --serve and URL modes), so Chromium, the
# software-WebGL flags, the server start and its PID-exact stop stay in one place. No browser code here.
#
# Usage:  manual-shots.sh [--out DIR] [--rc DIR | --base URL] [--only NAME]... [--dry-run] <spec>
#   --out DIR      where the PNGs go (created); default <spec-dir>/shots. One file per shot: <DIR>/<name>.png
#   --rc DIR       serve this rc/ tree with dashboard-preview for every shot (preview-shot --serve); replaces the
#                  spec's `rc` and `base` lines
#   --base URL     shoot <URL><path> from a server that is already running (preview-shot <url> <file>); replaces the
#                  spec's `rc` and `base` lines. --rc and --base together are a usage error
#   --only NAME    take only the named shot (repeatable); a NAME the spec does not define is a usage error
#   --dry-run      print each preview-shot command, take nothing, write nothing
#
# Spec format (UTF-8 text; one directive per line; blank lines and lines starting with # are ignored):
#   rc <dir>              rc/ tree to serve (relative to the spec file's directory)         [serve mode]
#   base <url>            base URL of a server already running, no trailing path            [url mode]
#   size <WxH>            default window size (preview-shot default 1280x800)
#   budget <ms>           default virtual-time budget (preview-shot default 25000)
#   prefix <mount>        default --prefix (serve mode only)
#   mock <file.json>      default --mock (serve mode only; relative to the spec file's directory)
#   shot <name> <path> [size=WxH] [budget=ms] [prefix=/m] [mock=f.json]
#                         one screenshot: <name> is [A-Za-z0-9._-]+ and unique; <path> starts with / and may carry a
#                         query (/model.html?device=ab12); no spaces in either. The key=value words override the
#                         defaults for this shot only.
#   `rc` and `base` are alternatives (both in one spec is an error); every shot needs one of them, from the spec or
#   from --rc/--base. A later size/budget/prefix/mock line replaces an earlier one for the shots after it.
#   Example:
#       rc ../my-module-ux/src/rc
#       size 1280x800
#       shot overview   /hmi
#       shot room-1     /model.html?device=ab12   budget=40000
#
# Env:    PREVIEW_SHOT (the shot tool; default preview-shot.sh beside this script) · the browser and server
#         variables are preview-shot's (PREVIEW_SHELL, PREVIEW_SERVER, ...; see its header)
# Exits:  0 every shot written · 1 a shot failed (the rest are still tried; each failure is named) · 3 usage/env
#         (bad option, unreadable or invalid spec, no rc/base, no shot tool). The spec is validated whole before
#         the first shot, so a bad line never leaves half a manual.
#
# Thin by design: every browser and server concern is preview-shot's (Go module go/internal/previewshot); this
# script only parses the spec and calls it, so it stays bash: nothing is left to port. A basic-auth or session-cookie login is not one of preview-shot's
# options, so a shot behind a login needs the page served by dashboard-preview (--rc) or a URL preview-shot accepts.
# VCS-free by design: version control is never invoked (kit-links L2).
set -euo pipefail

me="manual-shots"
die() { printf '%s: %s\n' "$me" "$*" >&2; exit 3; }
usage() { printf 'usage: manual-shots.sh [--out DIR] [--rc DIR | --base URL] [--only NAME]... [--dry-run] <spec>\n' >&2; }

out="" cli_rc="" cli_base="" dry=0 spec="" only=()
while [ $# -gt 0 ]; do
  case "$1" in
    -h|--help) usage; exit 0 ;;
    --out|--rc|--base|--only)
      [ $# -ge 2 ] || { usage; die "$1 needs a value"; }
      case "$1" in
        --out) out="$2" ;;
        --rc) cli_rc="$2" ;;
        --base) cli_base="$2" ;;
        --only) only+=("$2") ;;
      esac
      shift 2 ;;
    --dry-run) dry=1; shift ;;
    --) shift; break ;;
    -*) usage; die "unknown option: $1" ;;
    *) [ -z "$spec" ] || { usage; die "more than one spec: $spec and $1"; }; spec="$1"; shift ;;
  esac
done
if [ $# -gt 0 ]; then
  if ! { [ -z "$spec" ] && [ $# -eq 1 ]; }; then usage; die "more than one spec"; fi
  spec="$1"
fi
[ -n "$spec" ] || { usage; die "no spec file"; }
if ! { [ -f "$spec" ] && [ -r "$spec" ]; }; then die "cannot read spec: $spec"; fi
if [ -n "$cli_rc" ] && [ -n "$cli_base" ]; then usage; die "--rc and --base together"; fi

# The shot tool: PREVIEW_SHOT, else preview-shot.sh beside this script (the invoked path first, so a symlinked toolbelt
# copy with a stubbed member finds its own; then the real path).
tool="${PREVIEW_SHOT:-}"
if [ -z "$tool" ]; then
  d1="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
  d2="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
  if [ -x "$d1/preview-shot.sh" ]; then tool="$d1/preview-shot.sh"; else tool="$d2/preview-shot.sh"; fi
fi
if ! { [ -f "$tool" ] && [ -x "$tool" ]; }; then die "no shot tool at $tool (set PREVIEW_SHOT)"; fi

specdir="$(cd "$(dirname "$spec")" && pwd)"
[ -n "$out" ] || out="$specdir/shots"

# ---- parse: the whole spec is validated before any shot is taken ----
rc="" base="" size="" budget="" prefix="" mock=""
names=() paths=() sizes=() budgets=() prefixes=() mocks=()
lineno=0
bad() { die "$spec:$lineno: $*"; }
abs_in_spec() { case "$1" in /*) printf '%s' "$1" ;; *) printf '%s/%s' "$specdir" "$1" ;; esac; }
check_size() { [[ "$1" =~ ^[0-9]+x[0-9]+$ ]] || bad "size must be WxH (digits), got: $1"; }
check_budget() { [[ "$1" =~ ^[0-9]+$ ]] || bad "budget must be milliseconds (digits), got: $1"; }

while IFS= read -r line || [ -n "$line" ]; do
  lineno=$((lineno + 1))
  line="${line%$'\r'}"
  read -r -a w <<< "$line" || true
  [ "${#w[@]}" -gt 0 ] || continue
  case "${w[0]}" in '#'*) continue ;; esac
  key="${w[0]}"
  case "$key" in
    rc|base|size|budget|prefix|mock)
      [ "${#w[@]}" -eq 2 ] || bad "'$key' takes exactly one value"
      case "$key" in
        rc) rc="${w[1]}" ;;
        base) base="${w[1]}" ;;
        size) check_size "${w[1]}"; size="${w[1]}" ;;
        budget) check_budget "${w[1]}"; budget="${w[1]}" ;;
        prefix) prefix="${w[1]}" ;;
        mock) mock="${w[1]}" ;;
      esac ;;
    shot)
      [ "${#w[@]}" -ge 3 ] || bad "shot needs <name> <path>"
      name="${w[1]}" path="${w[2]}"
      [[ "$name" =~ ^[A-Za-z0-9._-]+$ ]] || bad "shot name must match [A-Za-z0-9._-]+, got: $name"
      case "$name" in .|..) bad "shot name cannot be $name" ;; esac
      for n in "${names[@]+"${names[@]}"}"; do [ "$n" != "$name" ] || bad "shot name used twice: $name"; done
      case "$path" in /*) ;; *) bad "shot path must start with /, got: $path" ;; esac
      s="$size" b="$budget" p="$prefix" m="$mock"
      for opt in "${w[@]:3}"; do
        case "$opt" in
          size=*) check_size "${opt#size=}"; s="${opt#size=}" ;;
          budget=*) check_budget "${opt#budget=}"; b="${opt#budget=}" ;;
          prefix=*) p="${opt#prefix=}" ;;
          mock=*) m="${opt#mock=}" ;;
          *) bad "unknown shot option: $opt (size= budget= prefix= mock=)" ;;
        esac
      done
      names+=("$name") paths+=("$path") sizes+=("$s") budgets+=("$b") prefixes+=("$p") mocks+=("$m") ;;
    *) bad "unknown directive: $key" ;;
  esac
done < "$spec"

[ "${#names[@]}" -gt 0 ] || die "$spec: no shot lines"
if [ -n "$rc" ] && [ -n "$base" ]; then die "$spec: both rc and base are set; pick one"; fi
if [ -n "$cli_rc" ]; then rc="$cli_rc"; base=""; fi
if [ -n "$cli_base" ]; then base="$cli_base"; rc=""; fi
[ -n "$rc" ] || [ -n "$base" ] || die "no rc or base: put one in $spec or pass --rc DIR / --base URL"
if [ -n "$rc" ]; then
  if [ -n "$cli_rc" ]; then rcdir="$rc"; else rcdir="$(abs_in_spec "$rc")"; fi
  [ -d "$rcdir" ] || die "rc is not a directory: $rcdir"
else
  for i in "${!names[@]}"; do
    if [ -n "${prefixes[$i]}" ] || [ -n "${mocks[$i]}" ]; then
      die "shot ${names[$i]}: prefix/mock apply to serve mode (rc) only"
    fi
  done
fi

for o in "${only[@]+"${only[@]}"}"; do
  found=0
  for n in "${names[@]}"; do [ "$n" != "$o" ] || found=1; done
  [ "$found" -eq 1 ] || die "--only $o: no such shot in $spec"
done

# ---- run ----
[ "$dry" -eq 1 ] || mkdir -p "$out"
ok=0 fail=0 failed=()
for i in "${!names[@]}"; do
  name="${names[$i]}"
  if [ "${#only[@]}" -gt 0 ]; then
    sel=0
    for o in "${only[@]}"; do [ "$o" != "$name" ] || sel=1; done
    [ "$sel" -eq 1 ] || continue
  fi
  file="$out/$name.png"
  if [ -n "$rc" ]; then
    cmd=("$tool" --serve "$rcdir" "$file" --path "${paths[$i]}")
    [ -z "${prefixes[$i]}" ] || cmd+=(--prefix "${prefixes[$i]}")
    if [ -n "${mocks[$i]}" ]; then cmd+=(--mock "$(abs_in_spec "${mocks[$i]}")"); fi
  else
    cmd=("$tool" "${base%/}${paths[$i]}" "$file")
  fi
  [ -z "${sizes[$i]}" ] || cmd+=(--size "${sizes[$i]}")
  [ -z "${budgets[$i]}" ] || cmd+=(--budget "${budgets[$i]}")
  if [ "$dry" -eq 1 ]; then
    printf 'DRY   %s  %s\n' "$name" "${cmd[*]}"
    continue
  fi
  rm -f "$file"
  if "${cmd[@]}" && [ -s "$file" ]; then
    printf 'OK    %s  %s\n' "$name" "$file"
    ok=$((ok + 1))
  else
    printf 'FAIL  %s  no screenshot at %s\n' "$name" "$file" >&2
    fail=$((fail + 1)) failed+=("$name")
  fi
done

if [ "$dry" -eq 1 ]; then exit 0; fi
printf 'SUMMARY  %s  shots=%d failed=%d out=%s\n' "$me" "$((ok + fail))" "$fail" "$out"
[ "$fail" -eq 0 ] || exit 1
exit 0
