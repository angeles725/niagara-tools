package com.x;
import javax.baja.sys.*;
public class Counter extends BComponent {
  public void started() {
  }
  public void changed(Property p, Context cx) {
    if (!isRunning()) return;
    boolean in = getIn().getValue();
    if (in && !lastIn) {
      setCount(getCount() + 1);
    }
    lastIn = in;
  }
  boolean lastIn;
}
