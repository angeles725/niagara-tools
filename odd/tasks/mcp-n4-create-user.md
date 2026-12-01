# mcp-n4 n4_create_user (issue #1350)

Branch `feat/n4-create-user-1350`, stacked on `feat/n4-create-role-1351` (PR #1352).

## Tasks

| ID | What | Status | Evidence |
|---|---|---|---|
| T1 | Implement n4_create_user: flat disabled add, baja:Password set, enable, read-back; password from an env prefix or a secret dir | done | 7e646f0b; go test ./internal/mcpn4/... ok |
| T2 | Fix the adversarial review findings JD-A-001..004, 006..011 (rename on collision, insecure-environment refusal, strength counting, secret value hygiene, journal scrub, --insecure-tls gate, secret-dir re-checks, dry-run scrub scope, test gaps) | in progress | fixes written, uncommitted, not yet reviewed; from go/: go build ./... , go vet ./internal/mcpn4/... ./cmd/... , gofmt -l internal/mcpn4 cmd (empty), go test ./internal/mcpn4/... ./internal/filesize/... all ok. RED→GREEN: A-001 TestCreateUserStopsBeforeThePasswordWhenTheStationRenamesTheUser; A-002 TestCreateUserNamesTheStationsRefusalOfAPasswordOverThisConnection, TestCreateUserDryRunShowsRequireHttpsForPasswordsOrUnknown; A-003 TestStrengthRuleCountsALetterThatIsNotUpperCaseAsLowerCase; A-004 TestCreateUserSecretValueHygiene; A-007 TestCreateUserJournalHoldsNoPasswordAStationEchoedOnSuccess; A-008 TestCreateUserRefusesAStationOnInsecureTLSWithoutTheOperatorsOptIn, TestAllowInsecureTLSPasswordsIsAFlagAndOnlyTheStationsOnInsecureTLSNeedIt; A-009 TestCreateUserSecretFileIsRecheckedAtEveryRead (post-open regular-file check is a race guard, not testable deterministically); A-006/010 TestCreateUserScrubFilterHoldsOnlyThePasswordsOfExecutedBatches + README security paragraph; A-011 untouched asserts the budget, exact token text, TestACreateUserTokenOfOneStationIsRefusedOnAnother (two-station rig). A-005 (T3) and A-012 untouched. |
| T3 | Live checks on a lab station (the issue's six), including the BOX encoding of the password strength struct and a first login | pending | |

## Notes

- JD-A-005 (live checks before release) is T3; JD-A-012 (`expiration` and the users-audit classifier) is descoped and recorded on the issue.
