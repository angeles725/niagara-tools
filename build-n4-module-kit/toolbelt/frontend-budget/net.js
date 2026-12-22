'use strict';
// net.js — the fake station: fetch and XMLHttpRequest answer the routes of js/contract.json (else `{}`) after a fixed
// latency on the fake clock. It counts every request, the requests in flight per path and the first data delivered,
// and tracks the open EventSource / WebSocket handles.
const fs = require('fs');
const path = require('path');

function readRoutes(rc) {
  let contract = {};
  try { contract = JSON.parse(fs.readFileSync(path.join(rc, 'js', 'contract.json'), 'utf8')); } catch (e) { contract = {}; }
  const sample = { string: 'ok', number: 0, boolean: true };
  return Object.entries(contract.routes || {}).map(([key, route]) => ({
    path: key.replace(/^[A-Z]+\s+/, ''),
    body: Object.fromEntries(Object.entries(route.fields || {}).map(([f, ty]) => [f, ty in sample ? sample[ty] : null]))
  }));
}

function makeNet(clock, opts) {
  const net = { requests: [], maxInflight: {}, firstDataAt: null, sockets: new Set() };
  const inflight = {};
  const pathOf = (url) => String(url).replace(/^[a-z]+:\/\/[^/]+/i, '').split(/[?#]/)[0];
  const bodyFor = (p) => { const r = opts.routes.find((x) => p.endsWith(x.path)); return r ? r.body : {}; };

  function start(url, answer) {
    const p = pathOf(url);
    net.requests.push({ t: clock.now, path: p });
    if (clock.cause && clock.cause.kind === 'interval') { clock.intervalCauses.add(clock.cause.id); }
    inflight[p] = (inflight[p] || 0) + 1;
    net.maxInflight[p] = Math.max(net.maxInflight[p] || 0, inflight[p]);
    let done = false;
    let tid = 0;
    const settle = (ok, value) => {
      if (done) { return; }
      done = true;
      clock.clear(tid);
      inflight[p]--;
      if (ok && net.firstDataAt === null) { net.firstDataAt = clock.now; }
      answer(ok, value);
    };
    tid = clock.internal(() => settle(true, bodyFor(p)), opts.latencyMs);
    return { abort: (why) => settle(false, why) };
  }

  const jsonHeaders = { get: (n) => (/^content-type$/i.test(n) ? 'application/json' : null) };
  function fetch(url, init) {
    const signal = init && init.signal;
    return new Promise((resolve, reject) => {
      const h = start(url, (ok, body) => {
        if (!ok) { const e = new Error('The operation was aborted'); e.name = 'AbortError'; reject(e); return; }
        resolve({ ok: true, status: 200, redirected: false, url: String(url), headers: jsonHeaders,
          json: () => Promise.resolve(body), text: () => Promise.resolve(JSON.stringify(body)) });
      });
      if (signal) { if (signal.aborted) { h.abort(); } else { signal.addEventListener('abort', () => h.abort()); } }
    });
  }

  function XMLHttpRequest() {
    this.readyState = 0; this.status = 0; this.responseText = ''; this.response = null; this.timeout = 0;
    this.responseType = ''; this.listeners = {};
  }
  XMLHttpRequest.prototype.open = function (method, url) { this.url = url; this.readyState = 1; };
  XMLHttpRequest.prototype.setRequestHeader = function () {};
  XMLHttpRequest.prototype.getResponseHeader = function (n) { return jsonHeaders.get(n); };
  XMLHttpRequest.prototype.addEventListener = function (type, fn) { (this.listeners[type] = this.listeners[type] || []).push(fn); };
  XMLHttpRequest.prototype.fire = function (type) {
    if (typeof this['on' + type] === 'function') { this['on' + type]({ type, target: this }); }
    (this.listeners[type] || []).forEach((fn) => fn({ type, target: this }));
  };
  XMLHttpRequest.prototype.send = function () {
    const x = this;
    let timer = 0;
    x.handle = start(x.url, (ok, body) => {
      clock.clear(timer);
      x.readyState = 4;
      x.status = ok ? 200 : 0;
      x.responseText = ok ? JSON.stringify(body) : '';
      x.response = !ok ? null : x.responseType === 'json' ? body : x.responseText;
      x.fire('readystatechange'); x.fire(ok ? 'load' : body); x.fire('loadend');
    });
    if (x.timeout > 0) { timer = clock.internal(() => x.handle.abort('timeout'), x.timeout); }
  };
  XMLHttpRequest.prototype.abort = function () {
    if (this.handle) { this.handle.abort('abort'); }
    if (this.readyState === 4) { this.readyState = 0; this.status = 0; }
  };

  function socket() {
    return function Socket() {
      net.sockets.add(this);
      this.readyState = 1;
      this.addEventListener = () => {};
      this.removeEventListener = () => {};
      this.send = () => {};
      this.close = () => { net.sockets.delete(this); this.readyState = 2; };
    };
  }
  net.globals = { fetch, XMLHttpRequest, EventSource: socket(), WebSocket: socket() };
  return net;
}

module.exports = { makeNet, readRoutes };
