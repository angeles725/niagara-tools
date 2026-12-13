define(['baja!'], function (baja) {
  'use strict';

  var cache = new Map();

  function write(v) {
    cache.set('last', v);
    return baja.Ord.make('station:|slot:/Setpoint').get().then(function (p) {
      return p.set({ slot: 'value', value: baja.Double.make(v) });
    });
  }

  function cmd(comp) {
    return comp.invoke({ slot: 'reset' }).then(function () {}).catch(function () {});
  }

  return { write: write, cmd: cmd };
});
