package com.example.ModuleA.model;

/** Pure stand-in for the request handler, not a registered servlet. */
public final class ReadingServlet {
  public interface Store {
    String read(int user) throws Exception;
  }

  private final Store store;

  public ReadingServlet(Store store) {
    this.store = store;
  }

  public String get(int user) throws Exception {
    String recipient = "user-" + user;
    String reading = store.read(user);
    return recipient + ":" + reading;
  }
}
