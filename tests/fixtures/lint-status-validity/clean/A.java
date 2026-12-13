package com.acme.mod;

public class A extends BComponent {
  boolean dead(BStatusNumeric sn) {
    return !sn.getStatus().isValid();
  }

  boolean full(BStatusNumeric sn) {
    return sn.getStatus().isFault() || sn.getStatus().isNull() || sn.getStatus().isDown() || sn.getStatus().isStale();
  }

  void other(Trend tr, Thing other) {
    if (a.isFault() || b.isNull()) return;
    if (!other.isOk()) return;
    log.fine("status " + tr.getStatus().isOk());
    boolean flag = tr.getStatus().isOk();
    assertTrue(tr.getStatus().isOk());
  }
}
