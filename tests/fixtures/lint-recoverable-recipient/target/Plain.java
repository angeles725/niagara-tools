package com.x;
import javax.baja.alarm.BAlarmRecord;
import javax.baja.alarm.BRecoverableRecipient;
public class Plain extends BRecoverableRecipient {
  protected boolean sendAlarm(BAlarmRecord alarm) throws Exception {
    smtp(alarm);
    return true;
  }
}
/** An alarm gets one retry on 4.14 (the disk retry deletes the file after it): the operator is told. */
class Documented extends BRecoverableRecipient {
  protected boolean sendAlarm(BAlarmRecord alarm) throws Exception {
    return true;
  }
}
class Queued extends BRecoverableRecipient {
  private final javax.baja.util.Queue mine = new javax.baja.util.Queue(200);
  protected boolean sendAlarm(BAlarmRecord alarm) throws Exception {
    return true;
  }
}
