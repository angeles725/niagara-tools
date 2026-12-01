### Fixed — mcp-n4: n4_spy_page refuses a tokened link name and every state-changing spy page by rule (issue #1276)

- `n4_spy_page` refuses, before any request, a path with a segment holding `$3ftoken$3d` (any letter case, wherever it
  sits, also under `nav/`): on a 4.14 station every spy action is a link whose name is the action plus the session's CSRF
  token, and such a spelling was sent until now. It also refuses the pages of the census of state-changing pages, as
  parent and child pairs compared without case (`util/gc` and `util/forceThreadDump`, the engine manager resets,
  `logSetup/<LEVEL>[-<log>]`, the network interface refresh, the schema manager clear, the diagnostic, schedule and orion
  managers, the reachable stations, the cache clears and the web dev setup switches). The two old exact paths are two
  rows of that table. A component a user named `Reset` under `nav/`, `sysManagers/engineManager` and
  `sysManagers/engineManager/hogs` are still read. The refusal names the rule (`tokened_link` or `action_page`) and says
  to give a path that is a page, not an action, and never echoes the token.
- A link refused by either rule is not returned in `links`; it is counted in `links_skipped` and named in the new
  `links_refused` list (`path` without the token value, and `rule`), so the reply never carries a live token. A form
  action is named without a token suffix. The `actions` of a 4.15 page (POST forms) are unchanged. The tool description,
  the README and the skill say it.
- Not done: the read-only lab step of the issue (read `util` and `sysManagers/engineManager` on a 4.14 station and record the
  masked link names) and the probe of gap B1484-G1; the census rows are from the issue, not re-measured.
