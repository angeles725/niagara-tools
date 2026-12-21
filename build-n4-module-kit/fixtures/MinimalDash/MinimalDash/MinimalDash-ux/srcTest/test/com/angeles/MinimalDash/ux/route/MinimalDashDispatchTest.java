/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.angeles.MinimalDash.ux.route;

import org.junit.Test;
import static org.junit.Assert.*;

import java.util.HashMap;
import java.util.Map;
import java.util.function.Function;

/**
 * Pure-Java unit tests for {@link MinimalDashDispatch#route} — the servlet router.
 *
 * <p>MinimalDashDispatch takes only plain-Java inputs (method, path, header/param
 * lookup functions), so every routing decision is testable in plain JUnit in
 * WSL with zero Niagara station (DUX1 pure-router pattern; mirrors
 * ModuleB's DashboardDispatchTest).
 * [ev: dashboard.md § DUX1 — ux servlet testable seam]</p>
 *
 * <p>Coverage:</p>
 * <ul>
 *   <li>path-traversal guard (".." / "\\" / NUL) → NotFound (404)</li>
 *   <li>missing X-Requested-With on /api/* → Redirect (302)</li>
 *   <li>unknown /api/* with XHR → NotFound (404)</li>
 *   <li>GET "/" → StaticResource("index.html")</li>
 *   <li>GET /api/status + XHR → Equipment</li>
 *   <li>a static asset path → StaticResource with the stripped path</li>
 * </ul>
 */
public class MinimalDashDispatchTest
{
  private static Function<String, String> xhrHeaders()
  {
    Map<String, String> h = new HashMap<String, String>();
    h.put("X-Requested-With", "XMLHttpRequest");
    return h::get;
  }

  private static Function<String, String> noHeaders() { return k -> null; }
  private static Function<String, String> noParams()  { return k -> null; }

  // --- Path-traversal guard → NotFound (404) --------------------------------

  @Test
  public void route_traversalDotDot_returnsNotFound()
  {
    MinimalDashDispatch.RouteAction a =
        MinimalDashDispatch.route("GET", "/../../etc/passwd", noHeaders(), noParams());
    assertTrue("'..' path must be NotFound",
        a instanceof MinimalDashDispatch.RouteAction.NotFound);
  }

  @Test
  public void route_traversalBackslash_returnsNotFound()
  {
    MinimalDashDispatch.RouteAction a =
        MinimalDashDispatch.route("GET", "/foo\\bar", noHeaders(), noParams());
    assertTrue("backslash path must be NotFound",
        a instanceof MinimalDashDispatch.RouteAction.NotFound);
  }

  // --- XHR guard on /api/* → Redirect (302) ---------------------------------

  @Test
  public void route_apiWithoutXhr_returnsRedirect()
  {
    MinimalDashDispatch.RouteAction a =
        MinimalDashDispatch.route("GET", "/api/status", noHeaders(), noParams());
    assertTrue("/api/* without XHR must be Redirect",
        a instanceof MinimalDashDispatch.RouteAction.Redirect);
    assertEquals(MinimalDashDispatch.REDIRECT_HOME,
        ((MinimalDashDispatch.RouteAction.Redirect) a).location);
  }

  // --- Unknown /api/* with XHR → NotFound (404) -----------------------------

  @Test
  public void route_unknownApiWithXhr_returnsNotFound()
  {
    MinimalDashDispatch.RouteAction a =
        MinimalDashDispatch.route("GET", "/api/unknown", xhrHeaders(), noParams());
    assertTrue("unknown /api/* must be NotFound",
        a instanceof MinimalDashDispatch.RouteAction.NotFound);
  }

  // --- GET "/" → StaticResource("index.html") --------------------------------

  @Test
  public void route_rootPath_returnsIndexHtml()
  {
    MinimalDashDispatch.RouteAction a =
        MinimalDashDispatch.route("GET", "/", noHeaders(), noParams());
    assertTrue("'/' must be a StaticResource",
        a instanceof MinimalDashDispatch.RouteAction.StaticResource);
    assertEquals("index.html",
        ((MinimalDashDispatch.RouteAction.StaticResource) a).path);
  }

  // --- GET /api/status + XHR → Equipment ------------------------------------

  @Test
  public void route_apiStatusWithXhr_returnsEquipment()
  {
    MinimalDashDispatch.RouteAction a =
        MinimalDashDispatch.route("GET", "/api/status", xhrHeaders(), noParams());
    assertTrue("/api/status + XHR must be Equipment",
        a instanceof MinimalDashDispatch.RouteAction.Equipment);
  }

  // --- Static asset path → StaticResource -----------------------------------

  @Test
  public void route_staticAsset_returnsStrippedPath()
  {
    MinimalDashDispatch.RouteAction a =
        MinimalDashDispatch.route("GET", "/css/main.css", noHeaders(), noParams());
    assertTrue("static path must be StaticResource",
        a instanceof MinimalDashDispatch.RouteAction.StaticResource);
    assertEquals("css/main.css",
        ((MinimalDashDispatch.RouteAction.StaticResource) a).path);
  }

  // --- a static file's Content-Type follows its extension --------------------

  @Test
  public void contentType_followsTheExtension()
  {
    String[][] cases = {
        { "index.html", "text/html;charset=UTF-8" }, { "js/store.js", "text/javascript;charset=UTF-8" },
        { "css/main.css", "text/css;charset=UTF-8" }, { "js/contract.json", "application/json;charset=UTF-8" },
        { "img/fan.svg", "image/svg+xml" }, { "img/fan.PNG", "image/png" }, { "font/a.woff2", "font/woff2" },
        { "js/app.js.map", "application/json;charset=UTF-8" }, { "a.bin", "application/octet-stream" },
        { "js", "application/octet-stream" }, { "a.js/readme", "application/octet-stream" } };
    for (String[] c : cases) assertEquals(c[0], c[1], MinimalDashDispatch.contentType(c[0]));
  }
}
