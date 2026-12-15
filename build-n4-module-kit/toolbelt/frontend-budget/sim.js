'use strict';
// sim.js — one simulated page: the fake clock, document and station, the scripts of index.html run in order in one
// vm context (classic scripts, as the browser loads them), and the numbers the metrics read.
const fs = require('fs');
const path = require('path');
const vm = require('vm');
const { makeClock } = require('./clock');
const { makeDom } = require('./dom');
const { makeNet, readRoutes } = require('./net');

const EPOCH = Date.UTC(2026, 0, 1);

class LoadFailure extends Error {}

/** The scripts of an html page, in order: { src } for <script src>, { inline } for a body. */
function scriptsOf(html) {
  const out = [];
  const re = /<script\b([^>]*)>([\s\S]*?)<\/script\s*>/gi;
  for (let m = re.exec(html); m !== null; m = re.exec(html)) {
    if (/\btype\s*=\s*["']?module/i.test(m[1])) { throw new LoadFailure('<script type="module"> is not supported by the harness'); }
    const src = /\bsrc\s*=\s*["']([^"']+)["']/i.exec(m[1]);
    if (src) { out.push({ src: src[1] }); } else if (m[2].trim() !== '') { out.push({ inline: m[2] }); }
  }
  return out;
}

function createSim(rc, opts) {
  const clock = makeClock();
  const net = makeNet(clock, { latencyMs: opts.latencyMs, routes: readRoutes(rc) });
  const dom = makeDom();
  class FakeDate extends Date {
    constructor(...a) { if (a.length) { super(...a); } else { super(EPOCH + clock.now); } }
    static now() { return EPOCH + clock.now; }
  }
  const quiet = { log() {}, info() {}, warn() {}, error() {}, debug() {}, trace() {} };
  const sandbox = Object.assign({}, dom.globals, net.globals, {
    setTimeout: clock.setTimeout, setInterval: clock.setInterval, clearTimeout: clock.clear, clearInterval: clock.clear,
    requestAnimationFrame: (fn) => clock.setTimeout(fn, 16), cancelAnimationFrame: clock.clear,
    Date: FakeDate, performance: { now: () => clock.now }, console: quiet,
    AbortController, AbortSignal, URL, URLSearchParams, TextEncoder, TextDecoder
  });
  vm.createContext(sandbox);
  vm.runInContext('var window = this, self = this, top = this, parent = this;', sandbox);
  const sim = { clock, net, dom, bytes: 0, files: 0, external: [] };

  sim.load = () => {
    const page = path.join(rc, 'index.html');
    for (const s of scriptsOf(fs.readFileSync(page, 'utf8'))) {
      let code = s.inline;
      let name = 'index.html (inline script)';
      if (s.src) {
        if (/^([a-z]+:)?\/\//i.test(s.src)) { sim.external.push(s.src); continue; }
        name = s.src.split(/[?#]/)[0].replace(/^\/+/, '');
        try { code = fs.readFileSync(path.join(rc, name), 'utf8'); } catch (e) { throw new LoadFailure('cannot read ' + name); }
        sim.files++;
      }
      sim.bytes += Buffer.byteLength(code);
      try { vm.runInContext(code, sandbox, { filename: name }); } catch (e) {
        throw new LoadFailure(name + ' threw: ' + String(e && e.message));
      }
    }
  };
  sim.advanceTo = clock.advanceTo;
  sim.setVisible = dom.setVisible;
  sim.pageChange = dom.pageChange;
  /** What stays registered with the page's host: document and window listeners, live intervals, open sockets. */
  sim.openSubscriptions = () => dom.listeners() + clock.liveIntervals() + net.sockets.size;
  return sim;
}

module.exports = { createSim, LoadFailure };
