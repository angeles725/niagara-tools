package com.x;
import javax.net.ssl.HttpsURLConnection;
class Verifier {
  void a() { HttpsURLConnection.setDefaultHostnameVerifier((h, s) -> true); }
  void b(HttpsURLConnection c) { c.setHostnameVerifier((h, s) -> { return true; }); }
  void c(HttpsURLConnection c) {
    c.setHostnameVerifier(new javax.net.ssl.HostnameVerifier() {
      public boolean verify(String h, javax.net.ssl.SSLSession s) { return true; }
    });
  }
  void d(HttpsURLConnection c, String want) { c.setHostnameVerifier((h, s) -> h.equals(want)); }
}
