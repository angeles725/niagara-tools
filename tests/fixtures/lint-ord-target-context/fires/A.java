package com.acme.mod;

public class A extends BComponent {
  public void doGo(Context cx) {
    OrdTarget t = ord.resolve(base, null);
    if (t.canWrite()) {
      ((BComponent) t.get()).set(prop, value, cx);
    }
    if (ord.resolve(base).canRead()) {
      go();
    }
    String who = cx.getUser().getUsername();
  }

  public void changed(Property p, Context cx) {
    log(getUser().getUsername());
  }
}
