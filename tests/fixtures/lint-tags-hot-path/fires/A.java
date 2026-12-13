package com.acme.mod;

public class A extends BComponent {
  public void changed(Property p, Context cx) {
    if (target.tags().contains(roomTag)) {
      refresh();
    }
  }
}
