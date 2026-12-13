package com.acme.mod;

public class A {
  BHistoryId idFor(BComponent point) {
    // history-id-name-ok: derived from the name by design; the import side re-keys on rename
    BHistoryId a = BHistoryId.make("/s/" + point.getName());
    // history-id-name-ok:
    return BHistoryId.make("/s/" + point.getName());
  }
}
