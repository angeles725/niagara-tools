package com.x;
import java.io.FileInputStream;
import java.security.KeyStore;
class Store {
  KeyStore load(java.io.File f, char[] pw) throws Exception {
    KeyStore ks = KeyStore.getInstance("JKS");
    try (FileInputStream in = new FileInputStream(f)) { ks.load(in, pw); }
    return ks;
  }
}
