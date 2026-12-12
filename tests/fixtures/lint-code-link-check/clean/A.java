package com.x;
import javax.baja.sys.*;
public class A extends BComponent {
  void checked(BComponent s, BComponent t, Context cx) {
    LinkCheck c = t.checkLink(s, s.getSlot("out"), t.getSlot("in"), cx);
    if (c.isValid()) t.linkTo(s, s.getSlot("out"), t.getSlot("in"), cx);
  }
  void other(Foo f) {
    f.linkTo(a, b);
    // t.linkTo(s, a, b);
  }
}
