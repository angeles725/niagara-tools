# MinimalDash on Prueba_4_15 — 2026-12-19

**Verified:** the station accepted both types, retained a changed facade value and reported a healthy servlet. **Separate proof needed:** an authenticated browser or HTTP client must receive the page and the XHR body. Neither a healthy servlet nor a redirect proves that.

## Live checks

1. Connect through the configured MCP-N4 client with expected station `Prueba_4_15` and version `4.15.6.20`. Before this test, BQL queries `select slotPath, name from MinimalDash:MinimalDash` and `select slotPath, name from MinimalDash:MinimalDashServlet` each returned zero rows without truncation. Do not add a second instance on replay.
2. Save and back up before changing configuration. The first row below includes [NextProbe](NEXTPROBE-415.md) and [NextThermostat](NEXTTHERMOSTAT-415.md). Each mutation used a matching dry run and read-back. MCP recorded five verified batches including the two saves.
3. Create `MinimalDashLab` (rt facade, `h:71777`) at the root and `MinimalDashServlet` (`h:71778`) under `Services`. No field link. Set only `MinimalDashLab.setpoint` from 0 to 22.5 °C. After saving, `status` remained 0, the setpoint was 22.5 and the servlet reported enabled, `{ok}`, empty fault cause. No custom Niagara action exists. The default `servletName` slot was empty; the Java getter returns `minimaldash`.
4. Unauthenticated loopback GETs to `/minimaldash/` and `/minimaldash/api/status` (the latter with `X-Requested-With: XMLHttpRequest`) both returned HTTP 302 without following redirects. Neither body matched the desired response. The MCP connection is authenticated, but its file and BQL readers are not arbitrary servlet clients.

The expected authenticated result is HTTP 200 for the [HTML shell](../../build-n4-module-kit/fixtures/MinimalDash/MinimalDash/MinimalDash-ux/src/rc/index.html) and HTTP 200 JSON `{"status":"ok"}` for the XHR. [StatusHandler](../../build-n4-module-kit/fixtures/MinimalDash/MinimalDash/MinimalDash-ux/src/com/angeles/MinimalDash/ux/route/StatusHandler.java) returns a constant, not the bean's setpoint. Do not count a login page, a mock response or this string alone as proof of data binding. Do not export cookies or browser archives.

## What remains for the browser

The installed ux archive still matched SHA-256 `395ed5b4315cfb118b30003c3cf9dabcc1d986219a717920b2e07e8d3fa38e34`. An isolated Java 8 run used the archive's `MinimalDashDispatch*.class` and `StatusHandler.class` bytes, not rebuilt application classes. The fixture's `MinimalDashDispatchTest` and `StatusHandlerTest` passed all nine cases under JUnit 4.13.2. From the ux fixture, `node srcTest/rc/spec/MinimalDashContractSpec.js` confirmed one consumer route. These are offline checks, not HTTP responses.

To finish the live check, use the operator's already signed-in browser on the approved station origin. With Network open, load `/minimaldash/` or `/minimaldash/index.html`. Confirm 200 HTML, the MinimalDash title and a displayed `status: ok`. The page requests `/minimaldash/api/status` with `X-Requested-With: XMLHttpRequest` automatically. Confirm 200, JSON content type, no redirect and exactly `{"status":"ok"}`. Opening the API in the address bar is not the same test: it lacks the XHR header. Record only status codes, media types and match booleans. Never export request headers, a HAR or browser state.

## Offline configuration restore and rollback

| UTC save | Batch | Backup ZIP SHA-256 | `config.bog` SHA-256 |
|---|---|---|---|
| 23:28:34 | `b9edf35c9eb44585b2e6a05596cddabd` | `755b85efc62a7900b6b0b6be4b1facf2114b93c7e650c0d143d7232564e3d0c3` | `a61617bbbb2efc1ec2aebc8271017328281368122e6ae390c1de1b7d40c621fc` |
| 23:30:28 | `c0fdf82501ac47879b6767c7e98c70d4` | `577d223f49e94a43e5d7b04713061d15847723880dd52c34193c004851eb6f0f` | `26db37c7d91a95baecd294c3222058cdbd17f52855522c2447c3ab89ef992f18` |

This exercise restores **the entire configuration graph**, not the entire machine or all ZIP members. Use a disposable directory inside a private lab, never a daemon's station directory. Keep the active station untouched. The two local MCP backups have root entry `config.bog` (not the `NAME/config.bog` layout of `station-pull`). Do not extract unrelated license or user files.

1. Verify both ZIP digests and mode 0600. Require exactly one root `config.bog`. Check the saved digest before writing. Create a new private directory, then its `config.bog` exclusively, mode 0600. Reopen the file and check the digest, ZIP CRCs and `file.xml` structure. The first restore yielded 44,925 bytes, 1,920 elements with handles and neither dashboard component.
2. Try the second restore to the existing destination: it must refuse before overwriting any bytes. The first digest was unchanged. Rename the first copy aside and restore the second snapshot into a new directory. The result was 45,017 bytes, 1,922 elements with handles and byte-identical to the saved station. `bognav <copy>/config.bog handle h:71777` and the equivalent for `71778` and `71391` independently resolved both dashboard components and NextProbe. Verify the stored setpoint and the exact three thermostat links in XML.
3. Move the newer copy aside and return the older copy. Recheck the first digest, counts, absence of both dashboard instances and unchanged NextProbe placement and thermostat connections. This passed, as did the final live-file digest check. Only the disposable copies were removed.

The test did not launch a second station, duplicate network activity, restore an account database, histories or alarms, or modify the active station from a backup. A boot and service-level disaster recovery drill requires a separately isolated runtime with no field access. The local report is `n4-platform/.lab/live-KBwiE3/offline.log`; no backup, station configuration or raw HTTP traffic is tracked.
