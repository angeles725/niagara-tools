### Added — the MS/TP trunk sheet in the driver guide, and `mstp-rotation.sh` (#1293)

- `types/driver-authoring.md` § 11.2: "MS/TP trunk sheet", one table to fill in per trunk (station and device MAC and
  Max Master, baud, length with its class, loads in unit loads, Max Info Frames and usage timeout, derived rotation
  figures, the `Tokens` baseline). Every row is marked vendor, code, derived or unknown; no figure is called "from the
  standard" without a clause (gap B1483-G3). The two figures with no source ("about 200 m at 115200 baud", "Max Master
  above the highest MAC adds scan time to every cycle") are named as such.
- New `toolbelt/mstp-rotation.sh --baud B --masters N [--frame-bytes n] [--max-info-frames F] [--usage-timeout
  20|35|85]`: the idle rotation, tokens per second, the station's hold, one missed Poll For Master, the dead-neighbour
  recovery (2 retries and 20 addresses scanned) and the poll-list ceiling per 5 s and 1 s bucket. Every line ends with
  "[derived, not measured]"; the formula is in the header (block 1483 §1483.5). 30 masters: 430 ms and 2.3 tokens per
  second at 9600 baud, 91 ms and 11.0 at 76800; dead neighbour 0.62 s and 0.46 s. Exit 2 on a usage error, as
  `mstp-plan` does.
- `tests/mstp-rotation.bats` MR1-MR6.
