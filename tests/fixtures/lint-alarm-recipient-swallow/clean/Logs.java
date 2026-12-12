package com.x;
import java.util.logging.Level;
import javax.baja.alarm.BAlarmRecipient;
import javax.baja.alarm.BAlarmRecord;
public class Logs extends BAlarmRecipient {
  public void handleAlarm(BAlarmRecord alarm) {
    try {
      post(alarm);
    } catch (Exception e) {
      log.log(Level.WARNING, "delivery failed", e);
      setLastFailureCause(e.toString());
    }
  }
  void cleanup() {
    try { close(); } catch (Exception e) { }
  }
}
class Other extends BComponent {
  public void handleAlarm(BAlarmRecord alarm) {
    try { post(alarm); } catch (Exception e) { }
  }
}
// public class Quoted extends BAlarmRecipient { void handleAlarm() { try { x(); } catch (Exception e) { } } }
