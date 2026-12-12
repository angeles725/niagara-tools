package com.x;
import javax.net.ssl.X509TrustManager;
// lint-ok: lab-only loopback test server, never shipped
class Lab implements X509TrustManager {
}
// lint-ok:
class Bare implements X509TrustManager {
}
class Far implements X509TrustManager {
}
