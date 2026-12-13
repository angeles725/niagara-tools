package com.acme.mod;

public class A extends BComponent {
  void addHistory(BNumericIntervalExt ext) {
    // history-name-ok: the import descriptor of the supervisor keys on this exact id
    ext.setHistoryName(BFormat.make("Boiler"));
    // history-name-ok:
    ext.setHistoryName(BFormat.make("Pump"));
  }
}
