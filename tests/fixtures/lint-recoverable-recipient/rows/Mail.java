package com.x;
import javax.baja.alarm.BAlarmRecord;
import javax.baja.alarm.BRecoverableRecipient;
public class Mail extends BRecoverableRecipient {
  protected boolean sendAlarm(BAlarmRecord alarm) throws Exception {
    try {
      smtp(alarm);
      return true;
    } catch (java.io.IOException e) {
      return false;
    }
  }
  boolean other() {
    try { x(); } catch (Exception e) { return false; }
    return true;
  }
}
class Hook extends Mail {
  protected boolean sendAlarm(BAlarmRecord alarm) throws Exception {
    try { smtp(alarm); } catch (Exception e) { log(e); return false; }
    return true;
  }
}
