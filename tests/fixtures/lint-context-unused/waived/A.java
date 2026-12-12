package com.x;
import javax.baja.sys.*;
public class A extends BComponent {
  // context-ok: the platform seeds this slot under the station user
  public void doWaived(Context cx) {
    ((BFoo) getParent()).setValue(1);
  }
  // context-ok: a lab-only reset
  @Override
  public void doLab(Context cx) {
    ((BFoo) getParent()).setValue(1);
  }
}
