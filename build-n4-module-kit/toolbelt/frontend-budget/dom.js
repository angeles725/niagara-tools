'use strict';
// dom.js — the fake document and window: event targets that count their listeners, elements that take any write,
// visibilityState/hidden with the visibilitychange event, location, storage. Only what a dashboard page touches.

function makeTarget() {
  const map = new Map();
  const t = {
    addEventListener(type, fn, opts) {
      const capture = typeof opts === 'boolean' ? opts : Boolean(opts && opts.capture);
      const list = map.get(type) || [];
      if (typeof fn === 'function' && !list.some((l) => l.fn === fn && l.capture === capture)) {
        list.push({ fn, capture, once: Boolean(opts && opts.once) });
      }
      map.set(type, list);
    },
    removeEventListener(type, fn, opts) {
      const capture = typeof opts === 'boolean' ? opts : Boolean(opts && opts.capture);
      map.set(type, (map.get(type) || []).filter((l) => !(l.fn === fn && l.capture === capture)));
    },
    emit(type, props) {
      const ev = Object.assign({ type, target: t, preventDefault() {}, stopPropagation() {} }, props);
      for (const l of [...(map.get(type) || [])]) {
        if (l.once) { t.removeEventListener(type, l.fn, l.capture); }
        l.fn.call(t, ev);
      }
    },
    listenerCount() { let n = 0; for (const l of map.values()) { n += l.length; } return n; }
  };
  return t;
}

function makeElement() {
  const el = makeTarget();
  const noop = () => undefined;
  Object.assign(el, {
    textContent: '', innerHTML: '', value: '', style: {}, dataset: {}, children: [], className: '',
    classList: { add: noop, remove: noop, toggle: noop, contains: () => false },
    appendChild: (c) => c, removeChild: (c) => c, setAttribute: noop, getAttribute: () => null,
    querySelector: () => makeElement(), querySelectorAll: () => [], getContext: () => null,
    getBoundingClientRect: () => ({ x: 0, y: 0, width: 1280, height: 800, top: 0, left: 0 }),
    focus: noop, blur: noop, click: noop
  });
  return el;
}

function makeDom() {
  const win = makeTarget();
  const doc = makeTarget();
  const cache = new Map();
  const pick = (sel) => { if (!cache.has(sel)) { cache.set(sel, makeElement()); } return cache.get(sel); };
  Object.assign(doc, {
    hidden: false, visibilityState: 'visible', readyState: 'complete', title: '', cookie: '',
    body: makeElement(), head: makeElement(), documentElement: makeElement(),
    querySelector: pick, getElementById: (id) => pick('#' + id), querySelectorAll: () => [],
    createElement: makeElement, createTextNode: (s) => ({ textContent: s })
  });
  const location = {
    href: 'http://station/', origin: 'http://station', pathname: '/', search: '', hash: '', reloads: 0, navigations: [],
    reload() { location.reloads++; },
    assign(u) { location.navigations.push(String(u)); },
    replace(u) { location.navigations.push(String(u)); }
  };
  const store = () => { const m = new Map(); return { getItem: (k) => (m.has(k) ? m.get(k) : null),
    setItem: (k, v) => { m.set(k, String(v)); }, removeItem: (k) => { m.delete(k); }, clear: () => m.clear() }; };
  const globals = {
    document: doc, location, localStorage: store(), sessionStorage: store(),
    navigator: { userAgent: 'frontend-budget-harness', onLine: true },
    addEventListener: win.addEventListener, removeEventListener: win.removeEventListener,
    innerWidth: 1280, innerHeight: 800, devicePixelRatio: 1
  };
  return {
    globals, doc, win, location,
    setVisible(v) { doc.hidden = !v; doc.visibilityState = v ? 'visible' : 'hidden'; doc.emit('visibilitychange'); },
    pageChange(hash) { location.hash = hash; win.emit('hashchange'); win.emit('popstate'); },
    listeners: () => doc.listenerCount() + win.listenerCount()
  };
}

module.exports = { makeDom };
