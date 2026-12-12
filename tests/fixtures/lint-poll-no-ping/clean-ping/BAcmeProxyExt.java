package com.x;
import javax.baja.driver.point.BProxyExt;
public class BAcmeProxyExt extends BProxyExt {
  public void poll() {
    try { readOk(send()); }
    catch (java.io.IOException e) { getDevice().ping(); readFail(e.toString()); }
  }
}
