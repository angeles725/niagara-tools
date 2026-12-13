package com.acme.mod;

public class A extends BComponent {
  void onDevice(String deviceName) {
    // slot-store-ok: a handful of devices, named by the operator, bounded by the licence
    add(deviceName, new BFolder());
    // slot-store-ok:
    add(deviceName, new BFolder());
  }
}
