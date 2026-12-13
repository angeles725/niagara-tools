package com.x;
import java.util.List;
class A extends BComponent {
  double temperature(BComponent c) {
    BStatusNumeric s = (BStatusNumeric) c.get("t");
    if (s == null || s.getStatus().isFault()) return Double.NaN;
    return s.getValue();
  }
  double sum(List<Double> xs) {
    if (xs.isEmpty()) return 0.0;
    double t = 0;
    for (double x : xs) t += x;
    return t;
  }
}
