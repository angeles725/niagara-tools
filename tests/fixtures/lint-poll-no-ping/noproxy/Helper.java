package com.x;
public class Helper {
  void poll(Target t) {
    try { t.read(); } catch (java.net.SocketTimeoutException e) { t.readFail("timeout"); }
  }
}
