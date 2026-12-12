package com.x;
import javax.baja.driver.point.BProxyExt;
public class BAcmeProxyExt extends BProxyExt {
  public void poll() {
    try {
      Object r = send();
      readOk(r);
      timeouts = 0;
    } catch (java.net.SocketTimeoutException e) {
      if (++timeouts >= 3) {
        readFail("timeout");
        getDevice().pingFail("3 timeouts in a row");
      }
    }
  }
  private int timeouts;
}
