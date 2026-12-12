package com.x;
import javax.net.ssl.X509TrustManager;
class TrustAll implements X509TrustManager {
  public void checkClientTrusted(java.security.cert.X509Certificate[] c, String a) {}
  public void checkServerTrusted(java.security.cert.X509Certificate[] c, String a) {}
  public java.security.cert.X509Certificate[] getAcceptedIssuers() { return new java.security.cert.X509Certificate[0]; }
}
