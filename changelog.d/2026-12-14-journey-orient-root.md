### Changed — orient-guard: a configurable legal root and an English override name (#1563)

- `BUILD_N4_LEGAL_ROOT_SUFFIX` sets the folder below `$HOME` that is the legal root (default
  `modulos_niagara_n4/Cliente`); a `..` component is exit 3. The test seam still wins and stays loud.
- `BUILD_N4_CLIENT_OVERRIDE=1` is the English name of the override; `BUILD_N4_CLIENTE_OVERRIDE` still works, and the
  English name decides alone when set. The FAIL row names the English variable.
- BUILD-LOOP §0.a defines `<client-path>` and both variables.
