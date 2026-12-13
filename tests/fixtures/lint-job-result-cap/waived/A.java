package com.acme.mod;

public class A extends BSimpleJob {
  public void run(Context cx) {
    for (Row r : page.rows()) {
      // job-cap-ok: one page of the query, at most 100 rows
      add(SlotPath.escape(r.name()), r.toComponent());
    }
    for (Row r : page.rows()) {
      // job-cap-ok:
      add(SlotPath.escape(r.name()), r.toComponent());
    }
  }
}
