package com.acme.mod;

public class A {
  void off() {
    Sys.setAuditor(null);
    Nre.auditor = null;
    com.tridium.sys.Nre.setSecurityAuditor(null);
  }
}
