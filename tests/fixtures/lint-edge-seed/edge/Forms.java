package com.x;
public class Forms extends BComponent {
  public void changed(Property p, Context cx) {
    boolean in = getIn().getValue();
    if (!in && last1) { off(); }
    last1 = in;
    if (in != last2) { flip(); }
    last2 = in;
    if (in && !this.last4) { up(); }
    this.last4 = in;
  }
  boolean last1;
  boolean last2;
  Boolean last4;
}
