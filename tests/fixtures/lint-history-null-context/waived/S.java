package com.acme.mod;

public class S extends BWebServlet {
  public void doAck(WebOp op) {
    // history-ctx-ok: the service checks the alarm class itself before it calls the helper
    alarmService.ackAlarm(record);
    // history-ctx-ok:
    alarmService.ackAlarm(other);
  }
}
