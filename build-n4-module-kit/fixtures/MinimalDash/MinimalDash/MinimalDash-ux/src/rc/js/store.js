/*
 * store.js — the poll loop and the page state; pages subscribe, nothing else calls the api service.
 * Poll: self-scheduled with setTimeout after each read settles (never setInterval), one read in flight at a
 * time, paused while the page is hidden and resumed with an immediate read when it is shown again
 * (types/dashboard.md, Poll loop reliability; types/frontend-standard.md, Network and transfer).
 * Recovery: a read failure after reloadAfterMs without a successful read reloads the page, so a kiosk does
 * not stay blank after a station restart (types/dashboard.md, kiosk recovery ladder).
 * Session loss: an api error with sessionEnded set (the login page answered instead of JSON) runs endSession()
 * once: the poll timer stops, one message is published, the page goes to login (types/dashboard.md, poll loop
 * reliability). A later poll sends nothing. A lazy chunk's import error that isSessionImportError matches calls
 * endSession() too. goToLogin is a seam for the node spec; the page default assigns cfg.loginUrl.
 */
var MinimalDashStore = (function () {
  function create(api, cfg, goToLogin) {
    var state = { status: null, error: null, sessionEnded: false, message: null };
    var subscribers = [];
    var lastOkAt = Date.now();
    var timer = null;
    var ended = false;
    var inFlight = false;
    var running = false;
    function hidden() { return typeof document !== 'undefined' && document.hidden === true; }
    function publish(next) {
      state = next;
      subscribers.forEach(function (fn) { fn(state); });
    }
    function endSession() {
      if (ended) { return; }
      ended = true;
      if (timer !== null) { clearInterval(timer); timer = null; }
      publish({ status: state.status, error: null, sessionEnded: true, message: cfg.sessionEndedText });
      (goToLogin || function () { location.assign(cfg.loginUrl); })();
    }
    function poll() {
      if (ended) { return Promise.resolve(); }
      return api.status(cfg).then(function (d) {
        if (ended) { return; }
        lastOkAt = Date.now();
        publish({ status: d, error: null, sessionEnded: false, message: null });
      }).catch(function (e) {
        if (e && e.sessionEnded) { endSession(); return; }
        if (ended) { return; }
        publish({ status: state.status, error: String(e), sessionEnded: false, message: null });
        if (Date.now() - lastOkAt > cfg.reloadAfterMs) { location.reload(); }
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
        if (ended || timer !== null) { return timer; }
        poll();
        timer = setInterval(poll, cfg.pollMs);
        return timer;
      start: function () {
        running = true;
        if (typeof document !== 'undefined') { document.addEventListener('visibilitychange', onVisibility); }
        tick();
        return function stop() {
          running = false;
          clearTimeout(timer);
          timer = null;
          if (typeof document !== 'undefined') { document.removeEventListener('visibilitychange', onVisibility); }
        };
      }
    };
  }
  return { create: create };
}());
if (typeof module !== 'undefined') { module.exports = MinimalDashStore; }
