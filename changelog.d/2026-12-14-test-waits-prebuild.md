### Changed — one prebuild helper for the Go binaries the bats suites exec (#1550)

- `tests/helpers/prebuild.bash`: `go_tool_bin_once <go-dir> <tool...>` makes a binary current once per bats run; a file
  that asks while another builds it waits for that build, and a failed build is exit 3 for every caller (never a skip).
- 21 suites call it in `setup_file` instead of their own `go_tool_bin ... >/dev/null` loop (`prebuild-helper.bats`).
- The name keeps `go_tool_bin`, which `go/internal/batshome` requires of a suite that changes HOME.
