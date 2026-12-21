/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.ux.route;

import com.example.ModuleA.history.HistoryReader;
import com.example.ModuleA.history.model.HistoryAnswer;
import com.example.ModuleA.history.model.HistoryRequest;
import java.io.IOException;
import java.io.InputStream;
import java.util.function.Function;
import javax.baja.nre.annotations.NiagaraType;
import javax.baja.sys.Clock;
import javax.baja.web.BWebServlet;
import javax.baja.web.WebOp;
import javax.servlet.http.HttpServletRequest;
import javax.servlet.http.HttpServletResponse;

/**
 * BModuleAHistoryServlet — the history chart's endpoint and page: {@code GET /modulea/api/history?id=&range=&max=}
 * answers one window of one history as JSON, every other path is a file of the {@code rc/} bundle.
 *
 * <p>A thin adapter: {@link HistoryRoute} decides the route, {@link HistoryRequest} parses and bounds the query
 * (a fixed range allow-list, a clamped point budget, an id checked for its shape), {@link HistoryReader} reads the
 * window with the request's own Context ({@code op}) and the answer's status and body come from
 * {@link HistoryAnswer}. A servlet thread is a request thread, not the engine thread, so the read may block here.</p>
 */
@NiagaraType
public class BModuleAHistoryServlet
  extends BWebServlet
{
  /*
   * Pre-slotomatic state: the AUTO region is absent. The build runs :slotomatic before :jar.
   */

  public BModuleAHistoryServlet() {}

  /** Mount prefix: the servlet is reachable at /modulea/. */
  @Override
  public String getServletName() { return "modulea"; }

  @Override
  public void doGet(WebOp op) throws Exception
  {
    HttpServletRequest req = op.getRequest();
    HttpServletResponse rsp = op.getResponse();
    Function<String, String> headers = req::getHeader;
    HistoryRoute.Action action = HistoryRoute.route(req.getMethod(), req.getPathInfo(), headers);
    switch (action.kind) {
      case HISTORY:
        answer(op, rsp, HistoryRequest.parse(req::getParameter, Clock.millis()));
        break;
      case REDIRECT:
        rsp.sendRedirect(action.arg);
        break;
      case STATIC:
        serveStatic(rsp, action.arg);
        break;
      default:
        rsp.sendError(HttpServletResponse.SC_NOT_FOUND);
    }
  }

  private static void answer(WebOp op, HttpServletResponse rsp, HistoryRequest.Parsed parsed) throws IOException
  {
    HistoryAnswer answer = parsed.request == null
        ? HistoryAnswer.badRequest(parsed.error)
        : HistoryReader.read(parsed.request, op);
    rsp.setStatus(answer.status);
    rsp.setContentType("application/json;charset=UTF-8");
    rsp.setHeader("Cache-Control", "no-store");
    rsp.getWriter().write(answer.body);
  }

  /** Reads {@code rc/<path>} from inside the jar. */
  private void serveStatic(HttpServletResponse rsp, String path) throws IOException
  {
    try (InputStream in = getClass().getClassLoader().getResourceAsStream("rc/" + path)) {
      if (in == null) {
        rsp.sendError(HttpServletResponse.SC_NOT_FOUND);
        return;
      }
      rsp.setContentType(HistoryRoute.contentType(path));   // before the first byte, or it is not sent
      byte[] buf = new byte[8192];
      int n;
      while ((n = in.read(buf)) != -1) rsp.getOutputStream().write(buf, 0, n);
    }
  }
}
