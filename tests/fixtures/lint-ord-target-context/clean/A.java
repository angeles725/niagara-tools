package com.acme.mod;

public class A extends BComponent {
  public void doGo(Context cx) {
    OrdTarget t = ord.resolve(base, cx);
    if (t.canWrite()) {
      ((BComponent) t.get()).set(prop, value, cx);
    }
    if (cx != null && cx.getUser() != null) {
      String who = cx.getUser().getUsername();
    }
  }

  public void doOp(WebOp op) {
    OrdTarget t = ord.resolve(base, op);
    if (t.canWrite() && op.getUser().getUsername() != null) {
      go();
    }
  }

  void helper(Context cx) {
    log(cx.getUser().getUsername());
  }
}
