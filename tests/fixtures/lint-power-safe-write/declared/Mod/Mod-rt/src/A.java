package com.acme.mod;

public class A {
  void save(byte[] data) throws IOException {
    File target = new File(Sys.getStationHome(), "shared/mod/state.json");
    try (OutputStream out = new FileOutputStream(target)) {
      out.write(data);
    }
  }
}
