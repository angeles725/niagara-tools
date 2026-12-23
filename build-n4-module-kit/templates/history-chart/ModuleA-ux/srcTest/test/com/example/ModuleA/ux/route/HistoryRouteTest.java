/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.ux.route;

import java.util.HashMap;
import java.util.Map;
import java.util.function.Function;
import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link HistoryRoute}; run it with {@code toolbelt/run-pure-test.sh}. */
public class HistoryRouteTest
{
  private static final Function<String, String> XHR = h -> "X-Requested-With".equals(h) ? "XMLHttpRequest" : null;
  private static final Function<String, String> NONE = h -> null;

  @Test
  public void theHistoryApiIsAGetWithTheXhrHeader()
  {
    assertEquals(HistoryRoute.Kind.HISTORY, HistoryRoute.route("GET", "/api/history", XHR).kind);
  }

  @Test
  public void anApiCallWithoutTheXhrHeaderIsRedirectedHome()
  {
    HistoryRoute.Action a = HistoryRoute.route("GET", "/api/history", NONE);
    assertEquals(HistoryRoute.Kind.REDIRECT, a.kind);
    assertEquals(HistoryRoute.REDIRECT_HOME, a.arg);
  }

  @Test
  public void theApiIsReadOnlyAndKnowsOneRoute()
  {
    assertEquals(HistoryRoute.Kind.NOT_FOUND, HistoryRoute.route("POST", "/api/history", XHR).kind);
    assertEquals(HistoryRoute.Kind.NOT_FOUND, HistoryRoute.route("PUT", "/api/history", XHR).kind);
    assertEquals(HistoryRoute.Kind.NOT_FOUND, HistoryRoute.route("GET", "/api/other", XHR).kind);
    assertEquals(HistoryRoute.Kind.NOT_FOUND, HistoryRoute.route("GET", "/api/history/x", XHR).kind);
  }

  @Test
  public void thePageAndItsAssetsAreStaticFiles()
  {
    assertEquals("index.html", HistoryRoute.route("GET", null, NONE).arg);
    assertEquals("index.html", HistoryRoute.route("GET", "", NONE).arg);
    assertEquals("index.html", HistoryRoute.route("GET", "/", NONE).arg);
    assertEquals("index.html", HistoryRoute.route("GET", "/index.html", NONE).arg);
    HistoryRoute.Action a = HistoryRoute.route("GET", "/js/store.js", NONE);
    assertEquals(HistoryRoute.Kind.STATIC, a.kind);
    assertEquals("js/store.js", a.arg);
    // each file is sent with the type its extension names, so a browser that honours nosniff runs the script
    String[][] cases = {
        { "index.html", "text/html;charset=UTF-8" }, { "js/store.js", "text/javascript;charset=UTF-8" },
        { "css/main.css", "text/css;charset=UTF-8" }, { "js/contract.json", "application/json;charset=UTF-8" },
        { "img/fan.svg", "image/svg+xml" }, { "img/fan.PNG", "image/png" }, { "font/a.woff2", "font/woff2" },
        { "js/app.js.map", "application/json;charset=UTF-8" }, { "a.bin", "application/octet-stream" },
        { "js", "application/octet-stream" }, { "a.js/readme", "application/octet-stream" } };
    for (String[] c : cases) assertEquals(c[0], c[1], HistoryRoute.contentType(c[0]));
  }

  @Test
  public void aPathThatClimbsOutOfTheBundleIsNotFound()
  {
    for (String bad : new String[] { "/../x", "/js/../../x", "/a\\b", "/a\0b", "/api/../index.html" })
      assertEquals(bad, HistoryRoute.Kind.NOT_FOUND, HistoryRoute.route("GET", bad, XHR).kind);
  }
}
