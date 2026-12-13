package com.acme.mod;

public class A extends BSimpleJob {
  static final int MAX_RESULTS = 500;

  public void run(Context cx) {
    int n = 0;
    for (Row r : table.rows()) {
      if (n++ >= MAX_RESULTS) break;
      add(SlotPath.escape(r.name()), r.toComponent());
    }
    for (int i = 0; i < 4; i++) {
      add("summary" + i, new BFolder());
    }
  }
}
