package com.x;
import javax.baja.sys.*;
public class A extends BComponent {
  void wire(BComponent s, BComponent t) {
    t.linkTo(s, s.getSlot("out"), t.getSlot("in"), null);
  }
  void raw(BComponent s, BComponent t) {
    t.add("l", new BLink(s, s.getSlot("out"), t.getSlot("in"), true));
  }
}
