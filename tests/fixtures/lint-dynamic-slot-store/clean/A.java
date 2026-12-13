package com.acme.mod;

public class A extends BComponent {
  private final List<String> names = new ArrayList<>();

  void onDevice(String deviceName) {
    add(SlotPath.escape(deviceName), new BFolder());
    add("fixed", new BFolder());
    add(null, new BFolder());
    names.add(deviceName, "x");
  }

  public void changed(Property p, Context cx) {
    add(SlotPath.escape(readingId()), BString.make("x"), Flags.TRANSIENT);
  }

  void prune(Property p) {
    remove(p);
  }
}
