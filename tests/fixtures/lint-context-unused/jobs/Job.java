package com.x;
import javax.baja.job.BSimpleJob;
import javax.baja.sys.Context;
public class Export extends BSimpleJob {
  public void run(Context cx) throws Exception {
    BFoo t = (BFoo) target.get();
    t.setValue(1);
  }
}
class Good extends BSimpleJob {
  public void run(Context cx) throws Exception {
    t.set(BFoo.value, BDouble.make(1), cx);
  }
}
class Own extends BSimpleJob {
  public void run(Context cx) throws Exception {
    setCount(1);
  }
}
class NotJob {
  public void run(Context cx) { t.setValue(1); }
}
// public class Quoted extends BSimpleJob { public void run(Context cx) { t.setValue(1); } }
