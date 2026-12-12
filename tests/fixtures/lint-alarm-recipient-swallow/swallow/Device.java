package com.x;
import javax.baja.alarm.BAlarmRecord;
import javax.baja.alarm.BRecoverableRecipient;
import javax.baja.driver.alarm.BAlarmDeviceExt;
public class Device extends BAlarmDeviceExt {
  void sendAlarm(BAlarmRecord a) {
    try { go(); }
    catch (java.io.IOException e) { /* ignore */ }
  }
  public void doRouteAlarm(BAlarmRecord a) {
    try {
      go();
    } catch (Exception e) {
      // later
    }
  }
}
class Mail extends BRecoverableRecipient {
  protected boolean sendAlarm(BAlarmRecord a) throws Exception {
    try { go(); } catch (Exception e) {}
    return true;
  }
}
