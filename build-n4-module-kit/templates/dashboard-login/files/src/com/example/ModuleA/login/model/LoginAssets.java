/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.login.model;

/**
 * LoginAssets — where a /login/&lt;path&gt; file comes from (BLoginTemplate.resourceToOrd; web-rt
 * LoginFileServlet strips "/login", so "/login/modulea-login/login.css" arrives as "/modulea-login/login.css").
 * Our files live under the asset prefix in this module's rc/ (src/rc/modulea-login, copied into the -rt jar by
 * its gradle file); any other path is Niagara's own login page file, so the stock page this template falls back
 * to (two-factor, other schemes) keeps its assets. Paths are checked before either branch: one with "..", a
 * backslash, a percent escape or a leading "//" maps to {@link #REJECTED}, a file that does not exist and has no
 * served extension, so neither this module nor Niagara's directory is searched with it.
 * LoginFileServlet only serves css/js/png/svg/gif/jpg/jpeg/txt/ico and only module:// ORDs, so nothing here is a
 * remote URL. The prefix never equals one of Niagara's own (core, ...). Pure Java.
 */
public final class LoginAssets
{
  /** The asset prefix, as the browser asks for it below /login. */
  static final String OURS = "/modulea-login/";

  /** What a rejected path maps to: no such file, and no extension LoginFileServlet serves. */
  static final String REJECTED = "module://ModuleA/rc/modulea-login/rejected";

  private LoginAssets() {}

  /** The module ORD (as text) of a /login/ file path. */
  public static String ord(String path)
  {
    if (path != null && unsafe(path)) return REJECTED;
    if (path != null && path.startsWith(OURS)) return "module://ModuleA/rc" + path;
    return "module://web/com/tridium/web/rc" + (path == null ? "" : path);
  }

  private static boolean unsafe(String path)
  {
    return path.contains("..") || path.indexOf('\\') >= 0 || path.indexOf('%') >= 0 || path.startsWith("//");
  }
}
