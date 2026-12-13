define(['baja!'], function (baja) {
  return baja.Ord.make('station:|slot:/Setpoint').get().then(function (p) {
    // bajascript-ok: the helper wraps a plain value for the REST fallback, never a Complex
    p.set(1);
    // bajascript-ok:
    p.set(2);
  });
});
