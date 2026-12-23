### Fixed — Two checks that reported healthy work as broken
- `n4_list_links` with `validate: true`: a link the station refuses as a duplicate is invalid only when the listing holds
  the same link twice. An installed link refused as a duplicate of itself gives `valid: null` and a `validation_note`
  (#1752).
- `kit-cite-resolve` no longer searches files that Git ignores, so a local lab copy cannot make a citation AMBIGUOUS and
  block a push (#1753).
