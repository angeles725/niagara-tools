/*
 * services/api.js — the only file that calls fetch (types/frontend-standard.md § Component layout).
 * Every request carries X-Requested-With (the servlet's XHR guard) and an abort signal: the caller's (a range change
 * aborts the read in flight) and a timeout of its own, so a hung connection ends as a failure.
 */
var ModuleAChartApi = (function () {
  /** The error of an ended session: the store ends the session on it, it is not a failure to retry. */
  function sessionEnded() {
    var e = new Error('session-ended');
    e.name = 'SessionEnded';
    e.sessionEnded = true;
    return e;
  }
  function getJson(cfg, path, outer) {
    var ctl = new AbortController();
    var timedOut = false;
    var timer = setTimeout(function () { timedOut = true; ctl.abort(); }, cfg.timeoutMs);
    if (outer) {
      if (outer.aborted) { ctl.abort(); } else { outer.addEventListener('abort', function () { ctl.abort(); }); }
    }
    return fetch(cfg.apiBase + path, {
      headers: { 'X-Requested-With': 'XMLHttpRequest' },
      signal: ctl.signal
    }).then(function (r) {
      clearTimeout(timer);
      if (!r.ok) { throw new Error('HTTP ' + r.status); }
      // A lost session answers the login HTML page: an ended session, not a JSON parse error (types/dashboard.md).
      if (r.redirected || /text\/html/.test(r.headers.get('Content-Type') || '')) { throw sessionEnded(); }
      return r.json();
    }, function (e) {
      clearTimeout(timer);
      throw timedOut ? new Error('timeout') : e;
    });
  }
  return {
    // The response fields the front end reads, per route: each must be declared in js/contract.json
    // (srcTest/rc/spec/ModuleAChartSpec.js checks it; types/dashboard.md DUX-CONTRACT1).
    reads: { 'GET /api/history': ['t', 'v', 'rollupMs', 'truncated'] },
    /** One window of one history: p = { id, range, max }; signal aborts the read. */
    history: function (cfg, p, signal) {
      return getJson(cfg, '/history?id=' + encodeURIComponent(p.id) + '&range=' + encodeURIComponent(p.range) +
        '&max=' + encodeURIComponent(p.max), signal);
    }
  };
}());
if (typeof module !== 'undefined') { module.exports = ModuleAChartApi; }
