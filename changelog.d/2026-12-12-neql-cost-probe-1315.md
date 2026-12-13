### Added — mcp-n4 `n4_neql_cost_probe`: time one NEQL select on a bounded subtree, ms per 1000 components (#1315)

- New read-only tool `n4_neql_cost_probe(neql, base_ord, repeat=3)`: no plan, no token, nothing journaled. It counts the components below `base_ord` (`select count(*) from baja:Component`), runs the same select as `n4_neql_query` `repeat` times, times each run, and returns `elapsed_ms`, `mean_ms`, `components`, `ms_per_1000`, `matches` and `index_settings` (the plain-valued slots of `Services/TagDictionaryService`, `null` with a note when unread).
- Hard caps, refused and never cut: a subtree above 10000 components is refused with the number found, and `repeat` is 1 to 5. A query with `|` is refused as `n4_neql_query` refuses it, so it cannot write.
- Every reply says the timing is taken on the tool's side and includes the BOX round trip, and warns that a run on a controller can load the engine.
- Not run on a station (lab station down): the figures, the names of the index setting slots, and the before and after comparison across a change to `Indexed Tags` (the live check named in the issue; kept in the README as pending).
