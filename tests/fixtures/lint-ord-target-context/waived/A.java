package com.acme.mod;

public class A extends BComponent {
  public void doGo(Context cx) {
    OrdTarget t = ord.resolve(base);
    // ord-context-ok: a fixed ORD of this module, resolved at start with the station context
    if (t.canWrite()) {
      go();
    }
    // ord-context-ok:
    if (ord.resolve(base).canRead()) {
      go();
    }
  }
}
