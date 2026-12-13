package com.acme.mod;

public class A {
  // never call Sys.setAuditor(null): it removes the audit trail
  String note = "Nre.auditor = null; Nre.setSecurityAuditor(x)";

  void ok() {
    Sys.getAuditor().audit(event);
    other.setAuditor(x);
  }
}
