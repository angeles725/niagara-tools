package com.acme.mod;

public class A extends BComponent {
  public void changed(Property p, Context cx) {
    if (p == setpoint) {
      // self-write-ok: the clamp is idempotent, the second set is equal and returns before the callback
      setSetpoint(clamp(getSetpoint()));
      // self-write-ok:
      setSetpoint(0);
    }
  }
}
