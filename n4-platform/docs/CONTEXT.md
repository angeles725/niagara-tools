# P6 — bounded context for a module request

`n4kit --context-json [--px-only] [--existing-facade] [--budget <bytes>] <request ...>` is documented in
[go/cmd/n4kit/CONTEXT.md](../../go/cmd/n4kit/CONTEXT.md), next to the command, so an export of `go/` (the P2
dispatch replay) carries the page its `N4KIT_CHECK=1` help test reads. It covers the dashboard intent and six literal operation
requests (build for 4.15, sign with Ángeles, install on the test station, check that it works, investigate a failure,
optimize the build); an immediately negated phrase does not route, and signing and gate evidence comes first on a
short budget. Its selector is
[go/internal/modulecontext](../../go/internal/modulecontext/modulecontext.go).

## Check the live-work citations offline

After editing [NEXT-GATES](NEXT-GATES.md), check the full checkout. The dispatch export includes the Go tests and synthetic documents, not the real operational guides. Exit 0 alone can hide `anchor_missing`. From the NEXT root in the [lab environment](../README.md), set `N4KIT` to the absolute path of the lab-built binary:

```bash
export N4KIT_ROOT="$PWD/build-n4-module-kit"
"$N4KIT" --context-json 'Install it on the test station' | /usr/bin/python3 -I -B -c '
import json, sys
p = json.load(sys.stdin)
assert not p["omissions"], p["omissions"]
assert [e["need"] for e in p["evidence"]] == ["test-window", "mcp-n4", "install-order", "console"]
assert all(not e["clipped"] for e in p["evidence"])
'
```

This selects guidance. It never contacts a station or authorizes an install.

## Dashboard handoff check

Compare the final answer with the selected evidence. In the [role trial](AGENT-TRIAL.md), a model cited the right example but still omitted the actual dependencies.

- For a servlet-backed SPA, require the plan to name the rt facade, ux resources, `BWebServlet` registration via `getServletName()`, and the relevant checks. A profile list is not a dependency list. The [MinimalDash example](../../build-n4-module-kit/types/dashboard.md) uses `nre` and `baja` in both parts, plus `web-rt`, the rt project and a compile-only servlet API in ux. Verify versions for the target.
- For an existing read-only facade, identify the existing contract instead of adding another facade or write endpoints. For PX only, do not add servlet or SPA profiles.
- If a required excerpt is missing or clipped, check the cited guide and target before proceeding. A selected packet is not a complete plan or permission to deploy.
