package com.acme.mod;

public class S extends BWebServlet {
  public void doPost(WebOp op) throws Exception {
    try (HistoryDbConnection c = db.getDbConnection(null)) {
      c.clearAllRecords(history);
    }
  }

  public void doGet(WebOp op) throws Exception {
    try (HistoryDbConnection c = db.getDbConnection(op)) {
      c.timeQuery(history, from, to);
    }
  }

  public void doAck(WebOp op) {
    alarmService.ackAlarm(record);
  }
}
