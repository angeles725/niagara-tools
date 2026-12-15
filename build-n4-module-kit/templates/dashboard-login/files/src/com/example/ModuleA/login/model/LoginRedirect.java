/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.login.model;

import com.example.kitCommon.model.SafePaths;

/**
 * LoginRedirect — where Niagara sends a user after a successful login: always the dashboard, whatever page they
 * came from; a page of the dashboard itself is kept. The login template stores the result as the session's
 * {@code originURI} (or, without a session, in the {@code niagara_origin_uri} cookie), which Niagara's
 * authenticator redirects to after the password checks out. Only a
 * station-relative path is ever returned, so the redirect cannot leave the station (the rule is kitCommon-rt
 * {@link SafePaths}). Pure Java.
 *
 * <p>DASHBOARD is the mount of the -ux servlet (BModuleAServlet.getServletName()): change both together.</p>
 */
public final class LoginRedirect
{
  /** The dashboard servlet's home. */
  public static final String DASHBOARD = "/modulea/";

  private static final String DASHBOARD_ROOT = "/modulea";

  /** Where the target is kept. */
  public enum Store { SESSION, COOKIE }

  /**
   * Where to keep the target: the web session's {@code originURI} when the request already has one, else the
   * {@code niagara_origin_uri} cookie that Niagara's own redirect reads when the session has none. An anonymous
   * hit on the login page then never creates a session.
   */
  public static Store store(boolean sessionExists) { return sessionExists ? Store.SESSION : Store.COOKIE; }

  private LoginRedirect() {}

  /** The page to land on after login, from the page the user was sent to the login from. */
  public static String target(String origin)
  {
    return SafePaths.dashboardTarget(origin, DASHBOARD_ROOT, DASHBOARD);
  }
}
