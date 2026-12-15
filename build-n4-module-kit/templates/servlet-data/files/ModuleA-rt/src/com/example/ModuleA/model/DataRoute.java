/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

/** DataRoute — the mount name and the routes of the servlet, zero-Baja. */
public final class DataRoute
{
  public enum Route { POINTS, NOT_FOUND }

  private DataRoute() {}

  /**
   * The servlet name (its mount: {@code /<name>/}): the module name in ASCII lower case plus {@code data}. Derived from
   * the module, never typed twice, so a second module's servlet does not collide with this one's.
   */
  public static String mount(String moduleName)
  {
    StringBuilder b = new StringBuilder();
    if (moduleName != null)
      for (int i = 0; i < moduleName.length(); i++)
      {
        char c = moduleName.charAt(i);
        b.append(c >= 'A' && c <= 'Z' ? (char) (c + ('a' - 'A')) : c);
      }
    return b.append("data").toString();
  }

  /** The route of a request's path info ({@code /points}, with or without a closing slash). */
  public static Route route(String pathInfo)
  {
    return "/points".equals(pathInfo) || "/points/".equals(pathInfo) ? Route.POINTS : Route.NOT_FOUND;
  }
}
