define(['baja!'], function (baja) {
  'use strict';

  function write(v) {
    return baja.Ord.make('station:|slot:/Setpoint').get().then(function (p) {
      p.set(v);
      return p.set({ slot: 'value', value: 23.5 });
    });
  }

  function cmd(comp) {
    return comp.invoke({ slot: 'reset', ok: function () {}, fail: function () {} });
  }

  var title = baja.lex('bajaui').get('dialog.ok');
  return { write: write, cmd: cmd, title: title };
});
