package com.acme.mod;

// serves no request and has no do<Action>: the module's own seed code
public class Seed {
  void seed() {
    HistoryDbConnection c = db.getDbConnection(null);
    c.clearAllRecords(history);
  }
}
