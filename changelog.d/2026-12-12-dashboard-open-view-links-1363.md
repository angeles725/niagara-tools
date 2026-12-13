### Added — `types/dashboard.md`: an open detail view refreshes its linked/writable structure (#1363)

- "Open detail view" now says the link and writable structure (which fields are linked, which are writable, their limits) refreshes on the same 30 s refresher as the charts, under the same rules (view open, tab visible, never two requests in flight), re-renders only the fields that changed, and refreshes once after a write answered `not-linked` or `not-writable-source`. The named test: a field that goes from unlinked to linked between two refreshes renders as linked without reopening the view.
- The kit has no SPA template, so the module's own tests carry that case. Pins: `tests/dashboard-frontend-patterns.bats` (LK1-LK3).
