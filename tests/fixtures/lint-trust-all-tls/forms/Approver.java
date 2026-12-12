package com.x;
import javax.baja.nre.security.ExemptionApprover;
class Approver implements ExemptionApprover {
  public boolean approveExemption(Object result) { return true; }
}
class Install { void go(ExemptionHandler f, Approver a) { f.setExemptionApprover(a); } }
