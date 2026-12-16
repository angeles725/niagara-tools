### Added — offline permissions and audit evidence (#1649)

- `n4-report` accepts `--users` and `--audit` to show target write bits and recorded events alongside inventory changes and links. The new `permissions` and `audit` sections are null when omitted. Neither verifies effective access or attributes a change to a person.
