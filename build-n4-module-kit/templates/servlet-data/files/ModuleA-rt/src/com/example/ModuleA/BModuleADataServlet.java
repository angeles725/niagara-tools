/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA;

import com.example.ModuleA.model.DataAccess;
import com.example.ModuleA.model.DataAccess.Verdict;
import com.example.ModuleA.model.DataQuery;
import com.example.ModuleA.model.DataReply;
import com.example.ModuleA.model.DataRoute;
import com.example.ModuleA.model.JsonOut;
import java.util.ArrayList;
import java.util.List;
import java.util.logging.Logger;
import javax.baja.naming.BOrd;
import javax.baja.nre.annotations.NiagaraProperty;
import javax.baja.nre.annotations.NiagaraType;
import javax.baja.sys.BComponent;
import javax.baja.sys.BINumeric;
import javax.baja.sys.BObject;
import javax.baja.user.BUser;
import javax.baja.web.BWebServlet;
import javax.baja.web.WebOp;
import javax.servlet.http.HttpServletResponse;

/**
 * BModuleADataServlet — a JSON data endpoint: {@code GET /<name>/points?path=a&path=b} answers the numeric value of up to
 * {@link DataQuery#MAX_PATHS} points below {@code scope}, one request for the whole list.
 *
 * <p>Lifecycle: {@link BWebServlet} registers the servlet in the station's URI space in its {@code started()} and
 * unregisters it in {@code stopped()}; an override of either calls {@code super} first, or the servlet is never
 * mounted. Drop one instance under the station's Services.</p>
 *
 * <p>The caller is the user of the {@link WebOp} (its Context), never {@code getRemoteUser()}. With no user the answer is
 * 401 and a JSON body, so a script ends the session once instead of parsing a login page. A point the caller cannot read
 * is answered as one that is not there. A reply over the size cap is 413, never a cut document. Every decision is in
 * {@code model/}; this class reads the station's answers into those and writes the result.</p>
 */
@NiagaraType
// The one subtree the servlet serves, as a slot ORD that ends in a slash, e.g. "station:|slot:/Drivers/". Empty (the
// default) serves nothing: a caller never names an absolute ORD.
@NiagaraProperty(
  name = "scope",
  type = "String",
  defaultValue = ""
)
public class BModuleADataServlet
  extends BWebServlet
{
  /*
   * Pre-slotomatic state: the AUTO region is absent. Run build.sh; it invokes :slotomatic before :jar.
   */

  private static final Logger LOG = Logger.getLogger("ModuleA.data");

  public BModuleADataServlet() {}

  /** Mount prefix: the servlet is reachable at /{prefix}/, derived from the module name (DataRoute.mount). */
  @Override
  public String getServletName() { return DataRoute.mount(getType().getModule().getModuleName()); }

  /** BWebServlet mounts the servlet here; the override only says why a mounted servlet answers nothing. */
  @Override
  public void started() throws Exception
  {
    super.started();
    if (getScope().trim().isEmpty()) LOG.warning("ModuleA data servlet: the scope slot is empty, so every read is answered 'not found'");
  }

  @Override
  public void doGet(WebOp op) throws Exception
  {
    BUser user = op.getUser();   // the caller, from the WebOp (its Context); getRemoteUser() is the container's name
    if (user == null)
    {
      send(op, DataAccess.status(Verdict.NO_USER), DataReply.error(DataAccess.code(Verdict.NO_USER)));
      return;
    }
    if (DataRoute.route(op.getPathInfo()) != DataRoute.Route.POINTS)
    {
      send(op, HttpServletResponse.SC_NOT_FOUND, DataReply.error("not-found"));
      return;
    }
    List<String> paths;
    try
    {
      paths = DataQuery.paths(op.getRequest().getParameterValues("path"));
    }
    catch (IllegalArgumentException e)
    {
      send(op, HttpServletResponse.SC_BAD_REQUEST, DataReply.error("bad-request"));
      return;
    }
    List<DataReply.Row> rows = new ArrayList<DataReply.Row>();
    for (String path : paths) rows.add(read(path, op));
    try
    {
      send(op, HttpServletResponse.SC_OK, DataReply.points(rows));
    }
    catch (JsonOut.TooLarge e)
    {
      send(op, DataReply.TOO_LARGE_STATUS, DataReply.error("too-large"));
    }
  }

  /** One row: the value of the point at {@code path} below the scope, resolved and permission-checked as the caller. */
  private DataReply.Row read(String path, WebOp op)
  {
    BObject found = find(path, op);
    boolean readable = found instanceof BComponent && ((BComponent) found).getPermissions(op).hasOperatorRead();
    Verdict verdict = DataAccess.read(true, found != null, readable);
    if (verdict == Verdict.OK && found instanceof BINumeric) return DataReply.Row.value(path, ((BINumeric) found).getNumeric());
    return DataReply.Row.error(path, verdict == Verdict.OK ? "not-numeric" : DataAccess.code(verdict));
  }

  private BObject find(String path, WebOp op)
  {
    String ord = DataQuery.ord(getScope(), path);   // throws when the scope is not set: a fault of the setup, not a missing point
    try
    {
      // lint-arbitrary-ord: reviewed the path passed DataQuery.path (no scheme, no pipe, no dot segment) and sits below the scope
      return BOrd.make(ord).get(this, op);
    }
    catch (RuntimeException e)
    {
      return null;   // an unresolved ORD or a syntax fault: this path is not there
    }
  }

  /** Write one JSON body with its status; the Cache-Control keeps a proxy from keeping station data. */
  private static void send(WebOp op, int status, String body) throws Exception
  {
    HttpServletResponse rsp = op.getResponse();
    rsp.setStatus(status);
    rsp.setContentType(JsonOut.CONTENT_TYPE);
    rsp.setHeader("Cache-Control", "no-store");
    rsp.getWriter().write(body);
  }
}
