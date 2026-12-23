package demo;
import javax.baja.web.*;
public class WithAuth extends BWebServlet {
  public void doPost(WebOp op) throws Exception {
    if (op.getUser() == null) { op.getResponse().sendError(401); return; }
    BComponent target = (BComponent) resolve(op);
    if (!target.getPermissions(op).hasOperatorWrite()) { op.getResponse().sendError(403); return; }
    target.set("setpoint", BString.make(op.getRequest().getParameter("v")), op);
  }
}
