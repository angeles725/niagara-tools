/*
 * config.js — the page's timing, budget and API base, one object (types/frontend-standard.md § Component layout).
 * Classic script + the DJS1 dual-export shim: the page loads it with <script src>, a Node harness requires it.
 * ranges is the server's allow-list (HistoryRequest.java): a range off it is a 400, so the page offers only these.
 */
var ModuleAConfig = {
  apiBase: '/modulea/api',
  id: '',
  defaultRange: '24h',
  ranges: ['1h', '6h', '24h', '7d', '30d'],
  budget: 600,
  pollMs: 30000,
  timeoutMs: 20000,
  loginUrl: '/login',
  sessionEndedText: 'The session ended; sign in again.'
};
if (typeof module !== 'undefined') { module.exports = ModuleAConfig; }
