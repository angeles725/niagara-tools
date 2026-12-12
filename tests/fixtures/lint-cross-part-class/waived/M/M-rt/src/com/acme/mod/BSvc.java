package com.acme.mod;
class BSvc {
  void start() throws Exception {
    // cross-part-ok: preloads on a lab station that has both parts
    Class.forName("com.acme.mod.ux.Helper");
    // cross-part-ok:
    Class.forName("com.acme.mod.ux.Helper");
  }
}
