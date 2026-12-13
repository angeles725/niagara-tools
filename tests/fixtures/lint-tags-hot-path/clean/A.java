package com.acme.mod;

public class A extends BComponent {
  private boolean room;

  public void started() {
    room = target.tags().contains(roomTag);
  }

  public void changed(Property p, Context cx) {
    if (room) {
      refresh();
    }
  }
}
