package com.x;
class A {
  void ok() {
    // gc-ok: the lab console verb, never on a live plant
    System.gc();
    System.gc();
    // gc-ok:
    Runtime.getRuntime().gc();
    // gc-ok: two lines up

    Runtime.gc();
  }
}
