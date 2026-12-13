package com.acme.mod;

public class A {
  void save(byte[] data) throws IOException {
    Path target = Paths.get(Sys.getStationHome().getPath(), "shared/mod/state.json");
    Path tmp = target.resolveSibling("state.json.tmp");
    try (FileOutputStream out = new FileOutputStream(tmp.toFile())) {
      out.write(data);
      out.getFD().sync();
    }
    Files.move(tmp, target, StandardCopyOption.ATOMIC_MOVE);
  }
}
