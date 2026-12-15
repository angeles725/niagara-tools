'use strict';
// run.js — frontend-budget: measure the page of a ux rc dir and compare each number with its budget.
// Usage: node run.js <ux-rc-dir> [--budget <file>]    Exits: 0 within budget, 1 over budget or the page did not load,
// 2 usage (bad argument, unreadable or invalid budget file, no index.html), 3 harness fault.
const fs = require('fs');
const path = require('path');
const { measure } = require('./measure');
const { LoadFailure } = require('./sim');

const USAGE = 'usage: frontend-budget.sh <ux-rc-dir> [--budget <file>]';
const DEFAULTS = path.resolve(__dirname, '..', '..', 'frontend-budget.defaults.json');
const KEYS = ['requestsPerMinuteVisible', 'requestsPerMinuteHidden', 'overlappingPolls', 'intervalPolls',
  'leakedSubscriptions', 'jsBytes', 'scriptFiles', 'timeToFirstDataMs'];

class Usage extends Error {}

function readBudget(file) {
  let doc;
  try { doc = fs.readFileSync(file, 'utf8'); } catch (e) { throw new Usage(file + ': cannot read the budget file'); }
  try { doc = JSON.parse(doc); } catch (e) { throw new Usage(file + ': not valid JSON: ' + e.message); }
  if (doc === null || typeof doc !== 'object' || Array.isArray(doc)) { throw new Usage(file + ': not a JSON object'); }
  for (const [k, v] of Object.entries(doc)) {
    if (!KEYS.includes(k)) { throw new Usage(file + ': unknown budget key ' + k); }
    if (typeof v !== 'number' || !(v >= 0)) { throw new Usage(file + ': ' + k + ' must be a number >= 0'); }
  }
  return doc;
}

function parse(argv) {
  const o = { rc: null, budget: null };
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--budget' && i + 1 < argv.length) { o.budget = argv[++i]; }
    else if (argv[i].startsWith('-') || o.rc !== null) { throw new Usage(USAGE); }
    else { o.rc = argv[i]; }
  }
  if (o.rc === null) { throw new Usage(USAGE); }
  return o;
}

function pick(o) {
  const rc = o.rc.replace(/\/+$/, '') || '/';
  if (!fs.existsSync(path.join(rc, 'index.html'))) { throw new Usage('frontend-budget: ' + o.rc + ': no index.html'); }
  const module = o.budget || (fs.existsSync(rc + '/frontend-budget.json') ? rc + '/frontend-budget.json' : null);
  const budget = Object.assign({}, readBudget(DEFAULTS), module ? readBudget(module) : {});
  const label = module ? module + ' over kit defaults (' + DEFAULTS + ')' : 'kit defaults (' + DEFAULTS + ')';
  return { rc, budget, label };
}

async function main(argv) {
  const opts = parse(argv);
  const { rc, budget, label } = pick(opts);
  console.log('frontend-budget: ' + opts.rc);
  console.log('budget: ' + label);
  const notes = [];
  process.on('unhandledRejection', (e) => notes.push('unhandled rejection in the page: ' + String(e && e.message)));
  let m;
  try { m = await measure(rc); } catch (e) {
    if (!(e instanceof LoadFailure) && !/^timer storm/.test(e.message)) { throw e; }
    console.log('FAIL ' + (e instanceof LoadFailure ? 'pageLoad ' : 'timers ') + e.message);
    console.log('frontend-budget: FAIL (the page could not be measured)');
    return 1;
  }
  let over = 0;
  for (const k of KEYS) {
    const bad = m[k] === null || m[k] > budget[k];
    over += bad ? 1 : 0;
    console.log((bad ? 'FAIL ' : 'PASS ') + k + ' ' + (m[k] === null ? 'never' : m[k]) + ' (budget <= ' + budget[k] + ')');
  }
  m.external.forEach((s) => console.error('frontend-budget: note: external script not measured: ' + s));
  m.errors.concat(notes).forEach((s) => console.error('frontend-budget: note: ' + s));
  console.log(over === 0 ? 'frontend-budget: PASS (' + KEYS.length + ' of ' + KEYS.length + ' metrics within budget)'
    : 'frontend-budget: FAIL (' + over + ' of ' + KEYS.length + ' metrics over budget)');
  return over === 0 ? 0 : 1;
}

main(process.argv.slice(2)).then((code) => { process.exitCode = code; }, (e) => {
  if (e instanceof Usage) {
    console.error(/^(usage|frontend-budget):/.test(e.message) ? e.message : 'frontend-budget: ' + e.message);
    process.exitCode = 2;
    return;
  }
  console.error('frontend-budget: harness fault: ' + (e && e.stack || e));
  process.exitCode = 3;
});
