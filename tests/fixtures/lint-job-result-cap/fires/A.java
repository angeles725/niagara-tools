package com.acme.mod;

public class A extends BSimpleJob {
  public void run(Context cx) {
    for (Row r : table.rows()) {
      add(SlotPath.escape(r.name()), r.toComponent());
    }
  }
}
