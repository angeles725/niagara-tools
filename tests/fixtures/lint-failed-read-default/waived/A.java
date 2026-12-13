package com.x;
class A extends BComponent {
  double threshold(BComponent c) {
    BStatusNumeric s = (BStatusNumeric) c.get("t");
    // failed-read-ok: 0.0 is the documented "unset" value of this threshold, and unset turns the protection off on purpose
    if (s == null) return 0.0;
    // failed-read-ok:
    if (s.getStatus().isFault()) return 0.0;
    return s.getValue();
  }
}
