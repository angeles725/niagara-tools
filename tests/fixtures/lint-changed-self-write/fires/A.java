package com.acme.mod;

public class A extends BComponent {
  public void changed(Property p, Context cx) {
    if (p == setpoint) {
      setSetpoint(clamp(getSetpoint()));
    }
    if (p == limit) {
      relimit();
    }
    if (p == lo) {
      setHi(getLo() + 1);
    } else if (p == hi) {
      setLo(getHi() - 1);
    }
  }

  private void relimit() {
    set(limit, BDouble.make(0));
  }
}
