package com.x;
public class A extends BComponent {
  // link-check-ok: one fixed source per target, wired at install
  void ok(BComponent t) {
    t.linkTo(s, a, b);
  }
  // link-check-ok:
  void bare(BComponent t) {
    t.linkTo(s, a, b);
  }
}
