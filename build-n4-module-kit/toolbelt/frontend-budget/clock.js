'use strict';
// clock.js — the fake clock. Timers never run on their own: advanceTo(t) fires them in time order, and after each one
// lets the page's promise chains settle, so a read that starts in a .then of a timer callback is seen at that instant.
const STORM = 400000;
const settle = () => new Promise((resolve) => setImmediate(resolve));

function makeClock() {
  const c = { now: 0, cause: null, intervalCauses: new Set(), errors: [], firings: 0 };
  const timers = new Map();
  let seq = 0;
  let nextId = 1;
  function add(fn, ms, every, page) {
    const id = nextId++;
    const delay = Math.max(0, Number(ms) || 0);
    timers.set(id, { id, fn, at: c.now + delay, seq: seq++, every: every ? Math.max(1, delay) : 0, page });
    return id;
  }
  const pageTimer = (every) => (fn, ms, ...args) => (typeof fn === 'function' ? add(() => fn(...args), ms, every, true) : 0);
  c.setTimeout = pageTimer(false);
  c.setInterval = pageTimer(true);
  c.clear = (id) => { timers.delete(id); };
  // internal: the fake station's own delays; they are not the page's timers and are never counted as its intervals.
  c.internal = (fn, ms) => add(fn, ms, false, false);
  c.liveIntervals = () => [...timers.values()].filter((t) => t.page && t.every > 0).length;
  function next() {
    let best = null;
    for (const t of timers.values()) {
      if (best === null || t.at < best.at || (t.at === best.at && t.seq < best.seq)) { best = t; }
    }
    return best;
  }
  c.advanceTo = async (target) => {
    for (let t = next(); t !== null && t.at <= target; t = next()) {
      if (++c.firings > STORM) { throw new Error('timer storm: more than ' + STORM + ' timer firings'); }
      c.now = t.at;
      if (t.every > 0) { t.at += t.every; t.seq = seq++; } else { timers.delete(t.id); }
      c.cause = t.page ? { kind: t.every > 0 ? 'interval' : 'timeout', id: t.id } : null;
      try { t.fn(); } catch (e) { c.errors.push(String(e && e.message)); }
      await settle();
      c.cause = null;
    }
    c.now = Math.max(c.now, target);
  };
  return c;
}

module.exports = { makeClock, settle };
