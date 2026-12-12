package com.x;
import javax.baja.driver.point.BProxyExt;
public class BAcmeProxyExt extends BProxyExt {
  public void poll() {
    try {
      Object r = send();
      readOk(r);
    } catch (java.net.SocketTimeoutException e) {
      readFail("timeout");
    }
  }
  public void poll2(Object response) {
    if (response == null) {
      readFail("no response");
    } else {
      readOk(response);
    }
  }
  public void poll3(Object response) {
    if (response != null) {
      readOk(response);
    } else {
      readFail("none");
    }
  }
  void other() {
    try { x(); } catch (RuntimeException e) { readFail("bug"); }
  }
  void fine() { readFail("bad value"); }
}
