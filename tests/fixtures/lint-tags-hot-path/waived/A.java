package com.acme.mod;

public class A extends BComponent {
  public void changed(Property p, Context cx) {
    // tags-hot-path-ok: the tag set is the input of this rule engine and changes with the component
    Object a = target.tags().get(id);
    // tags-hot-path-ok:
    Object b = target.tags().get(id);
  }
}
