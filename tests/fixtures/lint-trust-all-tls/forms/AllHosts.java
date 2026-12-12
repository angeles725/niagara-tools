package com.x;
import javax.net.ssl.HostnameVerifier;
class AllHosts implements HostnameVerifier {
  public boolean verify(String host, javax.net.ssl.SSLSession session) { return true; }
}
class SomeHosts implements HostnameVerifier {
  public boolean verify(String host, javax.net.ssl.SSLSession session) { return host.endsWith(".example.org"); }
}
