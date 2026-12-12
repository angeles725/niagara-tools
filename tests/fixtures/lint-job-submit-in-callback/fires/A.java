package com.x;
import javax.baja.sys.*;
public class A extends BComponent {
  public static final Action refresh = new Action(0);
  public void changed(Property p, Context cx) {
    new MyJob().submit(cx);
  }
  public void started() {
    Clock.schedulePeriodically(this, BRelTime.makeSeconds(5), refresh, null);
  }
  public void doRefresh(Context cx) {
    new MyJob().submit(cx);
  }
  public void readOk() {
    kick();
  }
  void kick() {
    MyJob j = new MyJob();
    j.submit(null);
  }
}
