package com.acme.mod;
class BSvc {
  void start() {
    try {
      Class.forName("com.acme.mod.ux.Helper");
    } catch (Exception e) {}
  }
}
