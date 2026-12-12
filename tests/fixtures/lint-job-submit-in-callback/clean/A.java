package com.x;
public class A extends BComponent {
  public void doRun(Context cx) {
    new MyJob().submit(cx);
  }
  public void changed(Property p, Context cx) {
    executor.submit(task);
    service.submit(job, cx);
  }
}
