package com.acme.mod;

public class A {
  void save(String instance, String name) {
    File accumulator = new File(Sys.getStationHome(), "shared/mod/" + instance + "-" + name + ".json");
    BOrd shared = BOrd.make("file:^mod/state.json");
  }
}
