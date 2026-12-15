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
  function create(api, cfg, goToLogin) {
    var state = { range: cfg.defaultRange, points: [], rollupMs: 0, truncated: false, loading: false,
      error: null, sessionEnded: false, message: null };
    var subscribers = [];
    var timer = null;
    var ended = false;
    var running = false;
    var current = null;
    var generation = 0;
    function hidden() { return typeof document !== 'undefined' && document.hidden === true; }
    function next(change) { return Object.assign({}, state, change); }
    function publish(s) {
      state = s;
      subscribers.forEach(function (fn) { fn(state); });
    }
    function unlisten() {
      if (typeof document !== 'undefined') { document.removeEventListener('visibilitychange', onVisibility); }
    }
    function halt() {
      running = false;
      clearTimeout(timer);
      timer = null;
      unlisten();
    }
    function endSession() {
      if (ended) { return; }
      ended = true;
      halt();
      if (current) { current.ctl.abort(); current = null; }
      publish(next({ loading: false, error: null, sessionEnded: true, message: cfg.sessionEndedText }));
      (goToLogin || function () { location.assign(cfg.loginUrl); })();
    }
    function schedule() {
      if (running && timer === null && current === null && !hidden()) { timer = setTimeout(tick, cfg.pollMs); }
    }
    function load() {
      if (ended) { return Promise.resolve(); }
      if (current !== null) { return current.promise; }
      var gen = generation;
      var req = { ctl: new AbortController(), promise: null };
      req.promise = api.history(cfg, { id: cfg.id, range: state.range, max: cfg.budget }, req.ctl.signal)
        .then(function (d) {
          if (gen !== generation || ended) { return; }
          publish(next({ points: thin(d.t, d.v, cfg.budget), rollupMs: d.rollupMs, truncated: d.truncated,
            loading: false, error: null }));
        }).catch(function (e) {
          if (e && e.sessionEnded) { endSession(); return; }
          if (gen !== generation || ended) { return; }
          publish(next({ loading: false, error: String(e) }));
        }).then(function () {
          if (current === req) { current = null; schedule(); }
        });
      current = req;
      return req.promise;
    }
    function tick() {
      timer = null;
      if (running && current === null && !hidden()) { load(); }
    }
    function onVisibility() {
      if (hidden()) { clearTimeout(timer); timer = null; } else if (current === null && timer === null) { tick(); }
    }
    function setRange(range) {
      if (ended || cfg.ranges.indexOf(range) === -1 || range === state.range) { return; }
      generation += 1;
      if (current) { current.ctl.abort(); current = null; }
      clearTimeout(timer);
      timer = null;
      publish(next({ range: range, points: [], rollupMs: 0, truncated: false, loading: true, error: null }));
      load();
    }
    return {
      subscribe: function (fn) { subscribers.push(fn); fn(state); },
      load: load,
      setRange: setRange,
      endSession: endSession,
      start: function () {
        if (ended) { return function stop() {}; }
        running = true;
        if (typeof document !== 'undefined') { document.addEventListener('visibilitychange', onVisibility); }
        tick();
        return halt;
      }
    };
  }
  return { create: create, thin: thin };
}());
if (typeof module !== 'undefined') { module.exports = ModuleAChartStore; }
