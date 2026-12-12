package com.x;
class Anon {
  Object tm = new javax.net.ssl.X509TrustManager() {
    public void checkClientTrusted(java.security.cert.X509Certificate[] c, String a) {}
    public void checkServerTrusted(java.security.cert.X509Certificate[] c, String a) {}
    public java.security.cert.X509Certificate[] getAcceptedIssuers() { return null; }
  };
}
