package com.acme.mod;

public class A extends BComponent {
  boolean dead(BStatusNumeric sn) {
    return sn.getStatus().isFault() || sn.getStatus().isNull();
  }

  void sample(Trend tr) {
    boolean ok = tr.getStatus().isOk();
    if (!ok) return;
  }

  void filter(Trend tr, BStatus st) {
    if (!tr.getStatus().isOk()) continue;
    if (!st.isOk()) { return; }
  }
}
