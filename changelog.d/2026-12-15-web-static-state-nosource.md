### Fixed — report-module SKIPs lint-web-static-state on a part with no web sources

- The lint never enters a -wb part, so on a -wb artifact it answers "no *.java to scan" (exit 3); report-module now shows that as a SKIP instead of an environment ERROR.
