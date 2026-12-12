package com.x;
import javax.baja.alarm.BAlarmRecord;
import javax.baja.alarm.BRecoverableRecipient;
public class Rethrow extends BRecoverableRecipient {
  protected boolean sendAlarm(BAlarmRecord alarm) throws Exception {
    if (!getEnabled()) return false;
    try {
      smtp(alarm);
      return true;
    } catch (java.io.IOException e) {
      throw e;
    }
  }
}
class NotRecipient {
  boolean sendAlarm() {
    try { x(); } catch (Exception e) { return false; }
    return true;
  }
}
