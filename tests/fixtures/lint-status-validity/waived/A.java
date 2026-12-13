package com.acme.mod;

public class A extends BComponent {
  boolean chart(BStatusNumeric sn) {
    // status-ok: a history sample is judged by its own rule; the chart shows every flag as a gap on purpose
    return sn.getStatus().isFault() || sn.getStatus().isNull();
  }

  boolean bare(BStatusNumeric sn) {
    // status-ok:
    return sn.getStatus().isFault() || sn.getStatus().isNull();
  }
}
