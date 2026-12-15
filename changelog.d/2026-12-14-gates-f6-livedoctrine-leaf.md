### Changed — the live-doctrine set is a leaf package, go/internal/livedoctrine (#1567 F6)

- `livedoctrine.Is(path)` replaces the pattern in prepush; cisteps (the ci-local gate table) and prepush import it, and
  cisteps no longer imports prepush. `prepush.IsLiveDoctrine` stays as a one-line delegate for internal/cardwidth.
- The cardwidth gate now also fires on a changed `go/internal/livedoctrine/**` file (was `go/internal/prepush/paths.go`).
