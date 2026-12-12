package com.x;
import javax.baja.driver.BDevice;
public class BAcmeDevice extends BDevice {
  public void doPing() {
    try { probe(); pingOk(); } catch (java.io.IOException e) { pingFail("no answer"); }
  }
}
