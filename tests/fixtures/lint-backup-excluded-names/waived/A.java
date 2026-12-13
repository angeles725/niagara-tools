package com.acme.mod;

public class A {
  void export() {
    // backup-excluded-ok: written for the operator to download, never restored
    File out = new File(Sys.getStationHome(), "shared/mod/export-backup.csv");
    // backup-excluded-ok:
    File bare = new File(Sys.getStationHome(), "shared/mod/bare-backup.csv");
  }
}
