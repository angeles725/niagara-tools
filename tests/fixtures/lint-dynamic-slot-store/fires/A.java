package com.acme.mod;

public class A extends BComponent {
  void onDevice(String deviceName) {
    add(deviceName, new BFolder());
  }

  public void changed(Property p, Context cx) {
    add(SlotPath.escape(readingId()), BString.make("x"));
  }

  public void onMessage(String msg) {
    record(msg);
  }

  void record(String id) {
    add(SlotPath.escape(id), BString.make(id), Flags.READONLY);
  }
}
