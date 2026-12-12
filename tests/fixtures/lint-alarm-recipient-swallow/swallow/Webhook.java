package com.x;
import javax.baja.alarm.BAlarmRecipient;
import javax.baja.alarm.BAlarmRecord;
public class Webhook extends BAlarmRecipient {
  public void handleAlarm(BAlarmRecord alarm) {
    try {
      post(alarm);
    } catch (Exception e) {
    }
  }
  void post(BAlarmRecord a) throws Exception { }
}
class Child extends Webhook {
  public void handleAlarm(BAlarmRecord alarm) {
    try { post(alarm); } catch (RuntimeException e) { }
  }
}
