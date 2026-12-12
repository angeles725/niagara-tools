package com.x;
public class Waived extends BComponent {
  public void changed(Property p, Context cx) {
    boolean in = getIn().getValue();
    if (in && !lastIn) { up(); }
    lastIn = in;
  }
  // edge-ok: the edge on a restart is wanted: the command is re-sent
  private boolean lastIn;
}
class Bare extends BComponent {
  public void changed(Property p, Context cx) {
    boolean in = getIn().getValue();
    if (in && !lastIn) { up(); }
    lastIn = in;
  }
  // edge-ok:
  private boolean lastIn;
}
