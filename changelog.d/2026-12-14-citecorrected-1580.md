### Added — kit-cite-resolve flags a live card that cites a corpus block with a "Corrected by" note (#1580)

- A `[ev: corpus Bnnn]` cite whose block holds `> **Corrected by Bmmm (date):**` is a `CORRECTED_BLOCK` row: card
  `file:line`, cited block, correcting block(s), date and note lines. `--strict` fails on it (the pre-push gate).
- No row when the same card also cites every correcting block; a history card (retros, ledger.d) is never flagged.
- `build-n4-module-kit/cite-corrected-baseline.txt` accepts known corrections (`<card> <cited> <correcting>`): the
  row stays RESOLVED and says "baselined". It holds the 5 live cites the sweep found (B512 and B33).
- A missing research root is still exit 3 naming the root, as for every corpus check; never a pass.
