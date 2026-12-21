/*
 * store.js — the poll loop and the page state; pages subscribe, nothing else calls the api service.
 * Poll: self-scheduled with setTimeout after each read settles (never setInterval), one read in flight at a
 * time, paused while the page is hidden and resumed with an immediate read when it is shown again
 * (types/dashboard.md, Poll loop reliability; types/frontend-standard.md, Network and transfer).
 * Recovery: the loop keeps polling through an outage. The first read that succeeds after an outage longer than
 * reloadAfterMs reloads the page once, so a kiosk picks up the restarted station. It never reloads while reads
 * fail: the browser would replace the page with its own error page, and nothing would poll again
 * (types/dashboard.md, kiosk recovery ladder).
 * Session loss: an api error with sessionEnded set (the login page answered instead of JSON) runs endSession()
 * once: the loop stops (no pending timer, no visibility listener, no new read is scheduled), one message is
 * published, the page goes to login (types/dashboard.md, poll loop reliability). A later poll sends nothing and
 * start() does nothing. A lazy chunk's import error that isSessionImportError matches calls endSession() too.
 * start() returns a stop function. goToLogin is a seam for the node spec; the page default assigns cfg.loginUrl.
 */
var MinimalDashStore = (function () {
  function hidden() { return typeof document !== 'undefined' && document.hidden === true; }
  function visibility(fn, on) {
    if (typeof document === 'undefined') { return; }
    if (on) { document.addEventListener('visibilitychange', fn); return; }
    document.removeEventListener('visibilitychange', fn);
  }
  function create(api, cfg, goToLogin) {
    var state = { status: null, error: null, sessionEnded: false, message: null };
    var subscribers = [];
    var lastOkAt = Date.now();
    var failing = false;   // a read failed since the last success
    var timer = null;
    var ended = false;
    var inFlight = false;
    var running = false;
    function publish(next) { state = next; subscribers.forEach(function (fn) { fn(state); }); }
    function halt() { running = false; clearTimeout(timer); timer = null; visibility(onVisibility, false); }
    function endSession() {
      if (ended) { return; }
      ended = true;
      halt();
      publish({ status: state.status, error: null, sessionEnded: true, message: cfg.sessionEndedText });
      (goToLogin || function () { location.assign(cfg.loginUrl); })();
    }
    function poll() {
      if (ended) { return Promise.resolve(); }
      return api.status(cfg).then(function (d) {
        if (ended) { return; }
        var back = failing && Date.now() - lastOkAt > cfg.reloadAfterMs;
        failing = false;
        lastOkAt = Date.now();
        publish({ status: d, error: null, sessionEnded: false, message: null });
        if (back) { location.reload(); }
      }).catch(function (e) {
        if (e && e.sessionEnded) { endSession(); return; }
        if (ended) { return; }
        failing = true;
        publish({ status: state.status, error: String(e), sessionEnded: false, message: null });
      });
    }
    function schedule() {
      if (running && timer === null && !hidden()) { timer = setTimeout(tick, cfg.pollMs); }
    }
    function settled() { inFlight = false; schedule(); }
    function tick() {
      timer = null;
      if (!running || inFlight || hidden()) { return; }
      inFlight = true;
      poll().then(settled, settled);
    }
    function onVisibility() {
      if (hidden()) { clearTimeout(timer); timer = null; } else if (!inFlight && timer === null) { tick(); }
    }
    return {
      subscribe: function (fn) { subscribers.push(fn); fn(state); },
      poll: poll,
      endSession: endSession,
      start: function () {
        if (ended) { return function stop() {}; }
        running = true;
        visibility(onVisibility, true);
        tick();
        return halt;
      }
    };
  }
  return { create: create };
}());
if (typeof module !== 'undefined') { module.exports = MinimalDashStore; }
