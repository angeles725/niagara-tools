package com.x;
import javax.baja.sys.*;
public class A extends BComponent {
  public void doReset(Context cx) {
    BFoo target = (BFoo) getParent();
    target.setValue(0);
  }
  public void doSet2(Context cx) {
    getParent().asComponent().set(BFoo.value, BDouble.make(1));
  }
  @NiagaraRpc(permissions = "w")
  public String rpcWrite(String v, Context ctx) {
    ((BFoo) getParent()).setValue(1);
    return "ok";
  }
  // context-ok:
  public void doBare(Context cx) {
    ((BFoo) getParent()).setValue(1);
  }
}
class H implements BIServerSideCallHandler {
  public BValue hello(BComponent comp, BValue value, javax.baja.sys.Context cx) throws Exception {
    comp.setValue(1);
    return null;
  }
}
