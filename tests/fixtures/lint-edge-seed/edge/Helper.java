package com.x;
public class Helper extends BComponent {
  public void onExecute() { step(); }
  void step() {
    boolean now = getIn().getValue();
    if (!lastNow && now) { fire(); }
    lastNow = now;
  }
  private boolean lastNow;
  void unused() { if (a && !lastOther) { x(); } lastOther = a; }
  boolean lastOther;
}
