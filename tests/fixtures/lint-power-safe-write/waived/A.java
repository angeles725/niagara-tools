package com.acme.mod;

public class A {
  void export(File chosen) throws IOException {
    File home = Sys.getStationHome();
    // power-safe-ok: a file the operator picked, rewritten whole on demand
    new FileOutputStream(chosen).close();
    // power-safe-ok:
    new FileOutputStream(chosen).close();
  }
}
