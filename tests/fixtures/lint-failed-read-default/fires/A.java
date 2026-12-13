package com.x;
class A extends BComponent {
  double temperature(BComponent c) {
    BStatusNumeric s = (BStatusNumeric) c.get("t");
    if (s == null || s.getStatus().isFault()) return 0.0;
    return s.getValue();
  }
}
