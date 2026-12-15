#!/usr/bin/env bash
# mstp-rotation.sh — the idle token rotation of an MS/TP trunk and what follows from it, every figure derived and none measured.
#
# Prints, for a baud rate and a master count: the idle rotation, the tokens per second, the station's hold (2 frames in flight, and Max Info Frames
# frames), one missed Poll For Master, the recovery of a dead neighbour (2 retries and 20 addresses scanned) and the poll-list ceiling per bucket (a
# 5 s cycle and a 1 s fast bucket, at 75 % busy and 2 poll threads). Each line ends with "[derived, not measured]". [ev: issue #1293]
# [ev: corpus B1483 §1483.5] [ev: corpus B1480 §1480.7]
#
# Formula ([INFER]: the structure is the token scheme as the vendors describe it; the standard's timers are not on disk, gap B1483-G3; nothing was
# measured on a trunk, gap B1483-G5). B = baud, t_byte = 10 / B, T_tok = 8 x t_byte (a token frame is 8 bytes), t_turn = 6, 4, 3, 2, 2, 2 ms at 9600,
# 19200, 38400, 57600, 76800, 115200 (the Tokens page), T_use = the usage timeout (20, 35 or 85 ms, default 20), T_fr(n) = n x t_byte for a frame of n
# bytes on the wire, header and CRC included (a 60-byte ReadPropertyMultiple is a 70-byte frame), t_gap = 10 ms (the Tx throttle):
#   idle rotation          T_rot  = N x (T_tok + t_turn)
#   tokens per second             = 1000 / T_rot
#   station hold, 2 frames        = 2 x (T_fr(n) + t_gap)           the poll service keeps 2 requests in flight per port
#   station hold, F frames        = F x (T_fr(n) + t_gap)           F = Max Info Frames, the ceiling of one hold, not a rate
#   one missed Poll For Master    = T_tok + T_use
#   dead neighbour                = 2 x (T_tok + T_use) + 20 x (T_tok + T_use)       a token retry and a scan of 20 addresses
#   poll lists per cycle C        = floor(0.75 x 2 x C / T_rot)     best case: no traffic but the polls, replies inside the hold
# Max Master above the highest MAC adds one Poll For Master per 50 tokens at the top node, well under 1 ms per rotation on average, and costs in
# recovery after a neighbour dies: the usage timeout dominates, so the dead-neighbour figure is nearly flat across bauds (0.46 to 0.62 s at 20 ms).
#
# Usage:  mstp-rotation.sh --baud B --masters N [--frame-bytes n] [--max-info-frames F] [--usage-timeout 20|35|85]
#         B: 9600, 19200, 38400, 57600, 76800 or 115200 · N: 1 to 128 · n: 1 to 511, default 70 · F: 1 to 100, default 20 · usage timeout default 20
# Exit:   0 printed · 2 usage (an unsupported baud, a missing or bad value, an unknown option; the code mstp-plan uses)
# VCS-free by design.
# Stays bash: one awk formula over six validated arguments, no I/O and no state. A Go twin would copy the same
# constants and share nothing with another tool.
set -u
usage() {
  printf 'usage: mstp-rotation.sh --baud B --masters N [--frame-bytes n] [--max-info-frames F] [--usage-timeout 20|35|85]\n' >&2
  exit 2
}
baud='' masters='' frame=70 mif=20 use=20
while [ $# -gt 0 ]; do
  [ $# -ge 2 ] || usage
  case "$1" in
    --baud) baud="$2" ;;
    --masters) masters="$2" ;;
    --frame-bytes) frame="$2" ;;
    --max-info-frames) mif="$2" ;;
    --usage-timeout) use="$2" ;;
    *) usage ;;
  esac
  shift 2
done
num() { case "$1" in '' | *[!0-9]*) return 1 ;; esac; [ "$1" -ge "$2" ] && [ "$1" -le "$3" ]; }
case "$baud" in 9600 | 19200 | 38400 | 57600 | 76800 | 115200) ;; *) usage ;; esac
if ! { num "$masters" 1 128 && num "$frame" 1 511 && num "$mif" 1 100; }; then usage; fi
case "$use" in 20 | 35 | 85) ;; *) usage ;; esac

exec awk -v B="$baud" -v N="$masters" -v n="$frame" -v F="$mif" -v U="$use" 'BEGIN {
  turn[9600] = 6; turn[19200] = 4; turn[38400] = 3; turn[57600] = 2; turn[76800] = 2; turn[115200] = 2
  tb = 10 / B * 1000; tok = 8 * tb; fr = n * tb; gap = 10
  rot = N * (tok + turn[B]); pfm = tok + U
  d = " [derived, not measured]"
  printf "idle rotation (%d masters, %d baud): %.0f ms%s\n", N, B, rot, d
  printf "tokens per second at idle: %.1f%s\n", 1000 / rot, d
  printf "station hold, 2 frames of %d bytes + 10 ms throttle: %.0f ms%s\n", n, 2 * (fr + gap), d
  printf "station hold at Max Info Frames %d, frames of %d bytes: %.0f ms%s\n", F, n, F * (fr + gap), d
  printf "one missed Poll For Master (token frame + usage timeout %d ms): %.0f ms%s\n", U, pfm, d
  dead = 22 * pfm
  printf "dead neighbour (2 retries and 20 addresses scanned, usage timeout %d ms): %.0f ms (%.2f s)%s\n", U, dead, dead / 1000, d
  printf "poll lists per 5 s cycle at 75 %% busy, 2 threads: %d%s\n", int(0.75 * 2 * 5000 / rot), d
  printf "poll lists per 1 s cycle (fast bucket): %d%s\n", int(0.75 * 2 * 1000 / rot), d
}'
