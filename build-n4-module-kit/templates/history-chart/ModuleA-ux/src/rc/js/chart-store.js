/*
 * chart-store.js — the chart's state and its reads; the page subscribes, nothing else calls the api service.
 * One read in flight per chart: load() while one is pending returns that read. A range change aborts the read in
 * flight, drops its answer if it arrives anyway (generation) and starts the read for the new range. A point budget
 * caps what reaches the chart (thin) and is sent as max= so the server caps it too.
 * Poll: self-scheduled with setTimeout after each read settles (never setInterval), paused while the page is hidden
 * and resumed with an immediate read when it is shown again (types/dashboard.md, Poll loop reliability).
 * Session loss: an api error with sessionEnded set (the login page answered instead of JSON) runs endSession() once:
 * the loop stops, the read in flight is aborted, one message is published, the page goes to login, and no later load,
 * setRange or start sends anything. goToLogin is a seam for the node spec; the page default assigns cfg.loginUrl.
 */
var ModuleAChartStore = (function () {
  /** The points of the parallel arrays t and v, at most budget (raised to 2) of them: evenly spaced, both ends kept. */
  function thin(t, v, budget) {
    var n = Math.min(t.length, v.length);
    var b = Math.max(2, budget);
    var count = Math.min(n, b);
    var out = [];
    for (var i = 0; i < count; i += 1) {
      var k = n <= b ? i : Math.floor(i * (n - 1) / (count - 1));
      out.push({ t: t[k], v: v[k] });
    }
    return out;
  }
  /* One chart's mutable state; the functions below take it as c so create() stays a short wiring function. */
  function context(api, cfg, goToLogin) {
    return { api: api, cfg: cfg, goToLogin: goToLogin, subscribers: [], timer: null, ended: false, running: false,
      current: null, generation: 0, onVisibility: null,
      state: { range: cfg.defaultRange, points: [], rollupMs: 0, truncated: false, loading: false,
        error: null, sessionEnded: false, message: null } };
  }
  function hidden() { return typeof document !== 'undefined' && document.hidden === true; }
  function next(c, change) { return Object.assign({}, c.state, change); }
  function publish(c, s) {
    c.state = s;
    c.subscribers.forEach(function (fn) { fn(c.state); });
  }
  function halt(c) {
    c.running = false;
    clearTimeout(c.timer);
    c.timer = null;
    if (typeof document !== 'undefined') { document.removeEventListener('visibilitychange', c.onVisibility); }
  }
  function endSession(c) {
    if (c.ended) { return; }
    c.ended = true;
    halt(c);
    if (c.current) { c.current.ctl.abort(); c.current = null; }
    publish(c, next(c, { loading: false, error: null, sessionEnded: true, message: c.cfg.sessionEndedText }));
    (c.goToLogin || function () { location.assign(c.cfg.loginUrl); })();
  }
  function schedule(c) {
    if (c.running && c.timer === null && c.current === null && !hidden()) {
      c.timer = setTimeout(function () { tick(c); }, c.cfg.pollMs);
    }
  }
  function load(c) {
    if (c.ended) { return Promise.resolve(); }
    if (c.current !== null) { return c.current.promise; }
    var gen = c.generation;
    var cfg = c.cfg;
    var req = { ctl: new AbortController(), promise: null };
    req.promise = c.api.history(cfg, { id: cfg.id, range: c.state.range, max: cfg.budget }, req.ctl.signal)
      .then(function (d) {
        if (gen !== c.generation || c.ended) { return; }
        publish(c, next(c, { points: thin(d.t, d.v, cfg.budget), rollupMs: d.rollupMs, truncated: d.truncated,
          loading: false, error: null }));
      }).catch(function (e) {
        if (e && e.sessionEnded) { endSession(c); return; }
        if (gen !== c.generation || c.ended) { return; }
        publish(c, next(c, { loading: false, error: String(e) }));
      }).then(function () {
        if (c.current === req) { c.current = null; schedule(c); }
      });
    c.current = req;
    return req.promise;
  }
  function tick(c) {
    c.timer = null;
    if (c.running && c.current === null && !hidden()) { load(c); }
  }
  function visibilityChanged(c) {
    if (hidden()) {
      clearTimeout(c.timer);
      c.timer = null;
    } else if (c.current === null && c.timer === null) {
      tick(c);
    }
  }
  function setRange(c, range) {
    if (c.ended || c.cfg.ranges.indexOf(range) === -1 || range === c.state.range) { return; }
    c.generation += 1;
    if (c.current) { c.current.ctl.abort(); c.current = null; }
    clearTimeout(c.timer);
    c.timer = null;
    publish(c, next(c, { range: range, points: [], rollupMs: 0, truncated: false, loading: true, error: null }));
    load(c);
  }
  function create(api, cfg, goToLogin) {
    var c = context(api, cfg, goToLogin);
    c.onVisibility = function () { visibilityChanged(c); };
    return {
      subscribe: function (fn) { c.subscribers.push(fn); fn(c.state); },
      load: function () { return load(c); },
      setRange: function (range) { setRange(c, range); },
      endSession: function () { endSession(c); },
      start: function () {
        if (c.ended) { return function stop() {}; }
        c.running = true;
        if (typeof document !== 'undefined') { document.addEventListener('visibilitychange', c.onVisibility); }
        tick(c);
        return function stop() { halt(c); };
      }
    };
  }
  return { create: create, thin: thin };
}());
if (typeof module !== 'undefined') { module.exports = ModuleAChartStore; }
