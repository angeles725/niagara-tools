### Fixed — mcp-n4 `n4_station_health` engine=true reports `suspended` and the current component and action (#1194)

- Read on a 4.15.6.20 station with `n4_spy_page`: the summary page of `sysManagers/engineManager` and its `hogs` page
  have the rows, titles and columns the reader looks for (hogs ranks start at 0), so the section parsed live.
- The summary page also prints `suspended`, `currentComponent` and `currentAction`, which the reply left out: `scan`
  gets `suspended`, and `current` {`component`, `action`} holds the text, `null` for the word an idle engine prints.
- A row the page does not have is `null` with a `*_note`, as for the other figures. The README live-check rows and the
  tool description no longer say the layout was not read on a station.
