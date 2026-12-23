/*
 * components/chart.js — pure functions that turn the store's state into the page: path() is the line's SVG path,
 * render() patches the elements (textContent and attributes only, never innerHTML).
 */
var ModuleAChart = (function () {
  var W = 600;
  var H = 200;
  function num(n) { return String(Math.round(n * 10) / 10); }
  /** The SVG path of points ({t, v}) scaled into a w x h box, y up; '' for no points. */
  function path(points, w, h) {
    if (points.length === 0) { return ''; }
    var t0 = points[0].t;
    var t1 = points[points.length - 1].t;
    var lo = Infinity;
    var hi = -Infinity;
    points.forEach(function (p) { lo = Math.min(lo, p.v); hi = Math.max(hi, p.v); });
    return points.map(function (p, i) {
      var x = t1 === t0 ? 0 : (p.t - t0) / (t1 - t0) * w;
      var y = hi === lo ? h / 2 : h - (p.v - lo) / (hi - lo) * h;
      return (i === 0 ? 'M' : 'L') + num(x) + ',' + num(y);
    }).join('');
  }
  function note(state) {
    if (state.sessionEnded) { return state.message; }
    if (state.error) { return 'error: ' + state.error; }
    if (state.loading) { return 'loading…'; }
    var s = state.points.length + ' points';
    if (state.rollupMs > 0) { s += ', one per ' + Math.round(state.rollupMs / 1000) + ' s'; }
    return state.truncated ? s + ' (cut short: only the newest records, the record cap was reached)' : s;
  }
  function render(root, state) {
    root.querySelector('#line').setAttribute('d', path(state.points, W, H));
    root.querySelector('#note').textContent = note(state);
    root.querySelector('#range').value = state.range;
  }
  return { path: path, render: render, width: W, height: H };
}());
if (typeof module !== 'undefined') { module.exports = ModuleAChart; }
