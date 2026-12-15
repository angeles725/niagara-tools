'use strict';
// measure.js — the two simulated sessions and the eight numbers they yield (see README.md § Metrics).
const { createSim } = require('./sim');

const MINUTE = 60000;
const VISIBLE_MS = 2 * MINUTE;
const HIDDEN_MS = 2 * MINUTE;
const NAV_CYCLES = 3;
const NAV_MS = 10000;
const SLOW_LATENCY_MS = 15000;
const SLOW_MS = 45000;

const round1 = (n) => Math.round(n * 10) / 10;
const overlap = (net) => Math.max(0, ...Object.values(net.maxInflight).map((n) => n - 1));

/** Session 1: a healthy station. Visible two minutes, hidden two minutes, shown again, then three page changes. */
async function healthy(rc) {
  const sim = createSim(rc, { latencyMs: 50 });
  sim.load();
  await sim.advanceTo(VISIBLE_MS);
  const visible = sim.net.requests.length;
  const baseline = sim.openSubscriptions();
  sim.setVisible(false);
  await sim.advanceTo(VISIBLE_MS + HIDDEN_MS);
  const hidden = sim.net.requests.length - visible;
  sim.setVisible(true);
  await sim.advanceTo(VISIBLE_MS + HIDDEN_MS + NAV_MS);
  for (let i = 0; i < NAV_CYCLES; i++) {
    sim.pageChange('#/page-' + (i + 1));
    await sim.advanceTo(sim.clock.now + NAV_MS);
  }
  return {
    sim, visible, hidden,
    leaked: Math.max(0, sim.openSubscriptions() - baseline),
    firstData: sim.net.firstDataAt
  };
}

/** Session 2: a station slower than the poll period, to see whether a read starts while another is in flight. */
async function slow(rc) {
  const sim = createSim(rc, { latencyMs: SLOW_LATENCY_MS });
  sim.load();
  await sim.advanceTo(SLOW_MS);
  return sim;
}

async function measure(rc) {
  const a = await healthy(rc);
  const b = await slow(rc);
  return {
    requestsPerMinuteVisible: round1(a.visible / (VISIBLE_MS / MINUTE)),
    requestsPerMinuteHidden: round1(a.hidden / (HIDDEN_MS / MINUTE)),
    overlappingPolls: Math.max(overlap(a.sim.net), overlap(b.net)),
    intervalPolls: Math.max(a.sim.clock.intervalCauses.size, b.clock.intervalCauses.size),
    leakedSubscriptions: a.leaked,
    jsBytes: a.sim.bytes,
    scriptFiles: a.sim.files,
    timeToFirstDataMs: a.firstData,
    errors: [...a.sim.clock.errors, ...b.clock.errors],
    external: a.sim.external
  };
}

module.exports = { measure };
