package com.acme.mod;

public class A extends BComponent {
  public void changed(Property p, Context cx) {
    if (p == setpoint) {
      double c = clamp(getSetpoint());
      if (c != getSetpoint()) setSetpoint(c);
    }
    if (p == limit) {
      BDouble n = BDouble.make(clamp(getLimit()));
      if (!n.equals(get(limit))) set(limit, n);
    }
    if (p == hi) {
      other.setHi(1);
      setLo(2);
    }
  }
}
