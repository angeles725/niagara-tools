package com.acme.mod;

public class A extends BComponent {
  void addHistory(BComponent point) {
    BNumericIntervalExt ext = new BNumericIntervalExt();
    ext.setHistoryName(BFormat.make("Boiler"));
    point.add("history", ext);
  }
}
