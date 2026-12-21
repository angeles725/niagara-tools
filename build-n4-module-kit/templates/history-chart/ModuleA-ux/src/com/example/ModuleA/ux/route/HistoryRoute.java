/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.ux.route;

import java.util.Locale;
import java.util.function.Function;

/**
 * HistoryRoute — the one decision the servlet makes about a request, with no station in reach (zero-Baja, a plain
 * JUnit test runs it; the servlet is a thin adapter over it).
 *
 * <p>Guards, in order: a path that climbs ({@code ..}, a backslash, NUL) is not found; an {@code /api/} call without
 * the {@code X-Requested-With} header is redirected home (a browser navigation, not the chart's own XHR); the history
 * api is a {@code GET} of exactly {@code /api/history}; every other api path is not found; any other path is a file of
 * the {@code rc/} bundle, {@code /} being the page.</p>
 */
final class HistoryRoute
{
  private HistoryRoute() {}

  /** Where an api call without the XHR header goes. */
  static final String REDIRECT_HOME = "/modulea/index.html";

  enum Kind { HISTORY, STATIC, REDIRECT, NOT_FOUND }

  /** What to do: the kind, and its argument (the bundle path of a STATIC, the target of a REDIRECT, else null). */
  static final class Action
  {
    final Kind kind;
    final String arg;

    Action(Kind kind, String arg)
    {
      this.kind = kind;
      this.arg = arg;
    }
  }

  static Action route(String method, String path, Function<String, String> headers)
  {
    String p = path == null || path.isEmpty() ? "/" : path;
    if (p.contains("..") || p.contains("\\") || p.contains("\0")) return new Action(Kind.NOT_FOUND, null);
    if (p.startsWith("/api/")) {
      if (headers.apply("X-Requested-With") == null) return new Action(Kind.REDIRECT, REDIRECT_HOME);
      if ("GET".equals(method) && "/api/history".equals(p)) return new Action(Kind.HISTORY, null);
      return new Action(Kind.NOT_FOUND, null);
    }
    if ("/".equals(p) || "/index.html".equals(p)) return new Action(Kind.STATIC, "index.html");
    return new Action(Kind.STATIC, p.startsWith("/") ? p.substring(1) : p);
  }

  /**
   * The Content-Type of a bundle file, from its extension: with {@code nosniff} a browser refuses a script or a style
   * sheet that names no type. An extension this list does not have is {@code application/octet-stream}. The same
   * method is in every dashboard servlet's router; change them together.
   */
  static String contentType(String path)
  {
    int dot = path.lastIndexOf('.');
    String ext = dot < 0 ? "" : path.substring(dot + 1).toLowerCase(Locale.ROOT);
    switch (ext) {
      case "html":  return "text/html;charset=UTF-8";
      case "js":    return "text/javascript;charset=UTF-8";
      case "css":   return "text/css;charset=UTF-8";
      case "json":
      case "map":   return "application/json;charset=UTF-8";
      case "svg":   return "image/svg+xml";
      case "png":   return "image/png";
      case "woff2": return "font/woff2";
      default:      return "application/octet-stream";
    }
  }
}
