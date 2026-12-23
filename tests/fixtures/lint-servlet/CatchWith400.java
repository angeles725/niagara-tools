package demo;
import javax.baja.web.*;
public class CatchWith400 extends BWebServlet {
  public void doPost(WebOp op) throws Exception {
    if (op.getUser() == null) { op.getResponse().sendError(401); return; }
    String raw = op.getRequest().getParameter("v");
    double v;
    try { v = Double.parseDouble(raw); }
    catch (NumberFormatException e) { op.getResponse().sendError(400); return; }
    BComponent target = (BComponent) resolve(op);
    if (!target.getPermissions(op).hasOperatorWrite()) { op.getResponse().sendError(403); return; }
    target.setDouble("setpoint", v);
  }
}
