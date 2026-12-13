package com.acme.mod;

public class S extends BWebServlet {
  public void doPost(WebOp op) throws Exception {
    try (HistoryDbConnection c = db.getDbConnection(op)) {
      c.clearAllRecords(history);
    }
  }

  public void doGet(WebOp op) throws Exception {
    BIHistory h = lookup(id);
    if (!h.getPermissions(op).hasOperatorRead()) return;
    try (HistoryDbConnection c = db.getDbConnection(op)) {
      c.timeQuery(h, from, to);
    }
  }

  public void doAck(WebOp op) {
    BAlarmClass ac = classOf(record);
    if (!op.getUser().check(ac, BPermissions.operatorWrite)) return;
    alarmService.ackAlarm(record);
  }
}
