/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.kitCommon.model;

import java.util.regex.Pattern;

/**
 * SafePaths — the redirect target and the asset path checks of a module's own pages. Only a station-relative path
 * of the module's own application is ever returned as a redirect target, and an asset path with a dot segment, a
 * backslash, a percent escape or a leading double slash is recognised before any lookup. Pure Java.
 */
public final class SafePaths
{
  /** A page of the application: a slash, plain path characters and an optional plain query. */
  private static final Pattern SAFE_PAGE = Pattern.compile("/[A-Za-z0-9._~/-]*(\\?[A-Za-z0-9._~=&-]*)?");

  private SafePaths() {}

  /**
   * The page to land on after login. {@code root} is the application's mount without a trailing slash
   * ({@code /app}) and {@code home} its home ({@code /app/}); a page below the root is kept when it is plain
   * (no dot segment, second slash, backslash, percent escape, space or control character), every other origin
   * lands on {@code home}.
   */
  public static String dashboardTarget(String origin, String root, String home)
  {
    if (origin == null || !origin.startsWith(root)) return home;
    String rest = origin.substring(root.length());
    if (rest.isEmpty()) return home;
    return SAFE_PAGE.matcher(rest).matches() && !rest.contains("..") && !rest.contains("//") ? origin : home;
  }

  /** True for an asset path that must not be looked up: "..", a backslash, "%" or a leading "//". */
  public static boolean isUnsafeAssetPath(String path)
  {
    return path.contains("..") || path.indexOf('\\') >= 0 || path.indexOf('%') >= 0 || path.startsWith("//");
  }
}
