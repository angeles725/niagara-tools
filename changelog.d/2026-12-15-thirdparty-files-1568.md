### Changed — shared vendored file discovery (#1568)

- `lint-vendor-floor` and `lint-vendored` now use `thirdparty.Files` to list `rc/vendor` and the third-party
  roots beside it. The floor still checks shipped scripts, including those in hidden directories, while the
  ledger still skips notes and lists files outside `vendor/` by their paths below `rc/`.
