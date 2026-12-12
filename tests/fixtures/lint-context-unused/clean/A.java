package com.x;
import javax.baja.sys.*;
public class A extends BComponent {
  public void doApply(Context cx) {
    BFoo target = (BFoo) getParent();
    target.set(BFoo.value, BDouble.make(0), cx);
  }
  public void doApplySetter(Context cx) {
    ((BFoo) getParent()).setValue(0, cx);
  }
  public void doSelf(Context cx) {
    setCount(0);
    this.setLabel("x");
  }
  public void doUses(Context cx) {
    log.fine(cx.getUser().getName());
    getParent().asComponent().setValue(2);
  }
  public void doNoCx() {
    target().setValue(3);
  }
  public void doJdk(Context cx) {
    resp.setStatus(200);
    list.set(0, "x");
  }
  // context-ok: the platform seeds this slot under the station user
  public void doWaivedAbove(Context cx) { setCount(1); }
  public void helper(Context cx) {
    ((BFoo) getParent()).setValue(1);
  }
}
class H implements BIServerSideCallHandler {
  private void helper(Context cx) { t.setValue(1); }
  public static void util(Context cx) { t.setValue(1); }
}
// class Quoted extends BComponent { public void doX(Context cx) { t.setValue(1); } }
