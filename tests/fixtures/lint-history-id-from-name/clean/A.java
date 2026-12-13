package com.acme.mod;

public class A extends BComponent {
  public static final Property historyId = newProperty(0, BHistoryId.NULL, null);

  void bind(BComponent point) {
    setHistoryId(BHistoryId.make("/" + Sys.getStation().getStationName() + "/" + point.getName()));
  }
}
