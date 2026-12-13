package com.acme.mod;

public class A extends BComponent {
  void addHistory(BComponent point) {
    BNumericIntervalExt ext = new BNumericIntervalExt();
    ext.setHistoryName(BFormat.make("%parent.parent.name%_%parent.name%"));
    point.add("history", ext);
  }
}
