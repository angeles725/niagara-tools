### Fixed — mcp-n4 `n4_read_tags` effective read on a 4.15.6.20 station (#1312)

- A direct Marker `n:point` over the implied `n:point` of a writable made under a folder reads
  `{value: "M", source: "direct"}` and `shadowed_implied: null`: an implied Marker has no value, so the key being
  present is what says the direct tag hides an implied one. The other implied ids stay `source: "implied"`.
- The README and the tool description say so. Tag groups are still not in `effective`.
