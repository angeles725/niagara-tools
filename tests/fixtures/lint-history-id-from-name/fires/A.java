package com.acme.mod;

public class A {
  BHistoryId idFor(BComponent point) {
    return BHistoryId.make("/" + Sys.getStation().getStationName() + "/" + point.getName());
  }
}
