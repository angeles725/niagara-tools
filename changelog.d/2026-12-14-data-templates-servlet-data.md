### Added — `scaffold-module.sh --type servlet-data`: a JSON data servlet that answers a lost session with 401 (#1547)

- `templates/servlet-data`: `BModuleADataServlet` (a `BWebServlet`, mounted by the framework in `started()` and
  unmounted in `stopped()`), `GET /<name>/points?path=a&path=b`, one request for up to 50 points.
- The caller is `op.getUser()`; no user is 401 with a JSON body, never a login page. Every answer is
  `application/json;charset=UTF-8` with `Cache-Control: no-store`; the body has a 64 KiB cap (413 over it).
- Baja-free `DataQuery` (bounded path list), `DataAccess` (user, then missing-or-unreadable), `DataRoute`, `DataReply`
  and `JsonOut` (escaping, byte cap), with 22 pure tests; the servlet only adapts.
- `scaffold-module-data.bats` pins the lifecycle, the 401 order, the cap and `lint-servlet --strict` clean, with a named
  mutation for each rule. `rpc-endpoint` and `servlet-data` join the usage text.
