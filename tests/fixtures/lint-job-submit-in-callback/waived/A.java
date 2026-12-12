package com.x;
public class A extends BComponent {
  public void changed(Property p, Context cx) {
    // job-submit-ok: one job per operator edit of this slot
    new MyJob().submit(cx);
    // job-submit-ok:
    new MyJob().submit(cx);
  }
}
