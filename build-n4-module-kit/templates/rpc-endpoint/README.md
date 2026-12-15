# templates/rpc-endpoint

What `scaffold-module.sh --type rpc-endpoint` emits: a component with two `@NiagaraRpc` methods, one that only reads
and one that writes, the pure classes behind them, and a BajaScript caller. It starts from the library fixture and
`files/` is laid over it (`go/internal/scaffoldmodule/typeoverlay.go`). This README is not emitted. The rules it
applies are in `types/security.md` § 2.7 (RPC permissions), `types/servlet-write.md` (the write check on the target)
and `types/data-access.md` § 8 (the two wires).

## What is in the module

| Part | File | Role |
|---|---|---|
| rt | `BModuleAEndpoint` | the thin adapter: reads the station's answers into booleans, calls the decisions, shapes the reply |
| rt | `model/RpcPayload` | bounds on what a caller sends: at most 50 paths, 200 characters each, a finite number of at most 1e9; no scheme, pipe, `..` or absolute path |
| rt | `model/RpcAccess` | who may do what: no user, then missing or unreadable, then write permission, then an operator slot |
| rt | `model/RpcReply` | the reply Map: JSON-safe values, an error row for a number JSON cannot carry |
| rt | `src/rc/js/rpcClient.js`, `rpcShape.js` | the caller: one `baja.rpc` per 50 paths, a write body checked before it leaves the page |

The three `model/` classes and `rpcShape.js` have no Baja or browser dependency, so `run-pure-test.sh --all <rt dir>`
and `node --test <rt dir>/srcTest/rc/*.test.js` run them without a station.

## Read-only and write are two methods

- `readPoints(List paths, Context cx)` has `permissions = "r"`: the station requires operator read on the endpoint
  component, and the method reads only. A path the caller cannot read is answered `not-found`, the same as a path that
  does not exist, so a refusal does not tell a caller which paths are there.
- `writePoint(Map request, Context cx)` has `permissions = "w"` and also checks operator write on the **target** it
  writes, because the annotation can only name the endpoint. The write runs with the caller's `Context`, so the
  station's audit names the user; a refusal is thrown and the browser's promise rejects.
- Neither method is `unrestricted`; `toolbelt/lint-niagara-rpc.sh` fails one that is.
- The last parameter of each method is `Context`: `NiagaraRpcUtil.rpc` appends the caller's Context to the decoded
  arguments and finds the method by those types, so a method without it is a `NoSuchMethodException`
  [ev: code NiagaraRpcUtil.java:84-123]. A JSON array arrives as `List`, an object as `Map`, any number as `double`
  [ev: code NiagaraRpcUtil.java:189-206].
- `transports` names every wire the method serves. `baja.rpc` rides BOX, so `TransportType.box` is listed; `web`
  serves `/rpc` [ev: code NiagaraRpcUtil.java:128-130].

## Set the scope before use

`BModuleAEndpoint.scope` is empty by default and an empty scope serves nothing. Set it to the one subtree the endpoint
may reach, a slot ORD ending in a slash such as `station:|slot:/Drivers/`. The caller only supplies a path below it.

## Why the JS is in `-rt`

The scripts are plain AMD modules with no build step, packaged into the `-rt` jar's `rc/` the way the dashboard login's
assets are (`templates/dashboard-login`). A bajaux view belongs in a `-ux` part, which is what `templates/bajascript-data`
emits. Whether a page loads `nmodule/<Module>/rc/js/...` from the `-rt` jar on a given station is not confirmed here
[INFER]; move `src/rc` to a `-ux` part if it does not.

## Grounding

- Official: `[CERT-doc]` `niagara-help/versions/4.15.6.20/devguide-clean/niagaraRpc.txt` (an RPC is invoked from FOX,
  BOX, BajaScript and a web servlet); the BajaScript call is `niagara-help/devguide-examples/examples/bajaScript/serverSideCall.js`.
- Station side: the annotation's attributes and the `permissions` default `"I"` [ev: code NiagaraRpc.java:15-23]; the
  permission checks the station runs itself [ev: code NiagaraRpcUtil.java:138-171]; the security rule
  [ev: corpus B752 §752.2].
