package com.x;
import javax.baja.driver.util.BIPollable;
public class BAcmePoll extends BComponent implements BIPollable {
  public void poll() {
    try { read(); }
    catch (java.io.IOException | RuntimeException e) {
      readFail(e.getMessage());
    }
  }
  // readFail("in a comment") in a timeout catch { } is not code
}
