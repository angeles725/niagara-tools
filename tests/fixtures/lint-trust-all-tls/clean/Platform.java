package com.x;
import java.security.KeyStore;
import javax.net.ssl.X509TrustManager;
class Platform {
  Object socket() throws Exception {
    return CertManagerFactory.getInstance().getClientSocketFactory(ClientTlsParameters.DEFAULT);
  }
  X509TrustManager first(Object[] tms) { return (X509TrustManager) tms[0]; }
  KeyStore empty() throws Exception {
    KeyStore ks = KeyStore.getInstance(KeyStore.getDefaultType());
    ks.load(null, null);
    return ks;
  }
  void host(javax.net.ssl.HttpsURLConnection c, String want) { c.setHostnameVerifier((h, s) -> h.equals(want)); }
  // class Fake implements X509TrustManager { }  and KeyStore.getInstance("JKS") in a comment
  String doc = "implements X509TrustManager; setExemptionApprover(a)";
}
