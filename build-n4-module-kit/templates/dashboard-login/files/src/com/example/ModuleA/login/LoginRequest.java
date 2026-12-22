/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.login;

import com.example.ModuleA.login.model.LoginPage;
import com.example.ModuleA.login.model.LoginRedirect;
import com.example.ModuleA.login.model.LoginView;
import com.example.ModuleA.login.model.PasswordStrength;
import com.example.ModuleA.login.model.SchemeChoice;
// Expected lint-private-api-import WARN: the session, LoginSupport and the stock login page have no javax.baja API.
// On a Niagara version change, rebuild, retest the login on a station and repin the web-rt vendorVersion floor.
import com.tridium.authn.BAuthenticationService;
import com.tridium.authn.BDigestAuthenticationScheme;
import com.tridium.web.CookieUtil;
import com.tridium.web.servlets.LoginSupport;
import com.tridium.web.session.NiagaraWebSession;
import com.tridium.web.session.WebSessionUtil;
import java.util.ArrayList;
import java.util.List;
import java.util.TimeZone;
import javax.baja.authn.BAuthenticationScheme;
import javax.baja.authn.BPasswordAuthenticationScheme;
import javax.baja.sys.Sys;
import javax.baja.timezone.BTimeZone;
import javax.baja.user.BPasswordStrength;
import javax.baja.user.BUserService;
import javax.servlet.http.Cookie;
import javax.servlet.http.HttpServletRequest;
import javax.servlet.http.HttpServletResponse;

/**
 * LoginRequest — reads what Niagara's login servlets left in the request, its cookies and the web session
 * (the same sources web-rt BDefaultLoginTemplate reads) into {@link LoginView.Inputs}, and points the
 * session's {@code originURI} (or the origin cookie) at the dashboard ({@link LoginRedirect}), which NiagaraAuthenticator redirects
 * to after the login. One-shot values (the failure-cause cookie, the session's resetError) are consumed here.
 */
final class LoginRequest
{
  static final String FAILURE_COOKIE = "niagara_failure_cause";
  static final String ORIGIN_COOKIE = "niagara_origin_uri";

  private LoginRequest() {}

  /**
   * Every login lands on the dashboard (a page of the dashboard itself is kept). An anonymous hit creates no web
   * session: with none, the target goes in the {@code niagara_origin_uri} cookie that Niagara's own redirect reads
   * ({@code LoginSupport.getOriginUri}) when the session has no {@code originURI}.
   */
  static void pointAtDashboard(HttpServletRequest req, HttpServletResponse resp)
  {
    String target = LoginRedirect.target(LoginSupport.getOriginUri(req));
    NiagaraWebSession session = WebSessionUtil.getSession(req, false);
    if (LoginRedirect.store(session != null) == LoginRedirect.Store.SESSION)
    {
      session.setAttribute("originURI", target);
      return;
    }
    Cookie cookie = CookieUtil.createCookie(ORIGIN_COOKIE, target, -1, true);
    cookie.setSecure(req.isSecure());
    resp.addCookie(cookie);
  }

  /** The inputs of {@link LoginView} for this request; consumes the failure-cause cookie. */
  static LoginView.Inputs inputs(HttpServletRequest req, HttpServletResponse resp)
  {
    NiagaraWebSession session = WebSessionUtil.getSession(req, false);
    String query = req.getQueryString();
    Object expires = attr(session, "passwordExpires");
    // the password screen is chosen from the station's schemes, not from the requested user, so an unknown name
    // and a known one get the same screen (SchemeChoice)
    String digest = BDigestAuthenticationScheme.TYPE.getTypeSpec().toString();
    return SchemeChoice.apply(new LoginView.Inputs(), stationSchemeTypes(), digest)
        .username(LoginSupport.getRequestedUsername(req))
        .secure(req.isSecure())
        .forceReset(Boolean.TRUE.equals(attr(session, "forceReset")))
        .passwordExpires(expires instanceof Long ? (Long) expires : null)
        .networkUser(Boolean.TRUE.equals(attr(session, "networkUser")))
        .authFail(query != null && query.contains("auth=fail"))
        .failureCause(takeFailureCause(req, resp));
  }

  /** The {@code module:Type} of every scheme the station supports, or null when they cannot be read. */
  static List<String> stationSchemeTypes()
  {
    try
    {
      List<String> types = new ArrayList<String>();
      for (BAuthenticationScheme s : BAuthenticationService.getService().getSupportedSchemes())
        types.add(s.getType().getTypeSpec().toString());
      return types;
    }
    catch (Exception e)
    {
      return null;
    }
  }

  /**
   * The password strength rules of the user's authentication scheme as a plain {@link PasswordStrength}, or null when
   * the user or the scheme is unknown, or the scheme is not a password one. Only the forced-change screen reads it
   * (after sign-in); the Baja types stop here, so {@link PasswordStrength#json} needs none.
   */
  static PasswordStrength strengthOf(String username)
  {
    if (username == null) return null;
    try
    {
      BUserService users = (BUserService) Sys.getService(BUserService.TYPE);
      BAuthenticationScheme scheme = users.getAuthenticationSchemeForUser(username);
      if (!(scheme instanceof BPasswordAuthenticationScheme)) return null;
      BPasswordStrength s = ((BPasswordAuthenticationScheme) scheme).getGlobalPasswordConfiguration()
          .getPasswordStrength();
      return new PasswordStrength(s.getMinimumLength(), s.getMinimumUpperCase(), s.getMinimumLowerCase(),
          s.getMinimumDigits(), s.getMinimumSpecial(), s.getMaximumLength());
    }
    catch (Exception e)
    {
      return null;
    }
  }

  /** The session's resetError (one-shot, as the stock template does), or null. */
  static String takeResetError(HttpServletRequest req)
  {
    NiagaraWebSession session = WebSessionUtil.getSession(req, false);
    if (session == null) return null;
    Object error = session.removeAttribute("resetError");
    return error == null ? null : "The password could not be changed: " + error;
  }

  /** "25 Nov 2026, 3:40 PM" in the station's time zone. */
  static String expiresText(Long millis)
  {
    return LoginPage.expiresText(millis, stationZone());
  }

  /** The station's time zone ({@code BTimeZone.getLocal()}); the JVM default when the station gives none. */
  private static TimeZone stationZone()
  {
    try
    {
      BTimeZone zone = BTimeZone.getLocal();
      return zone == null || zone.isNull() ? TimeZone.getDefault() : zone.getJavaTimeZone();
    }
    catch (Exception e)
    {
      return TimeZone.getDefault();
    }
  }

  private static Object attr(NiagaraWebSession session, String name)
  {
    return session == null ? null : session.getAttribute(name);
  }

  private static String takeFailureCause(HttpServletRequest req, HttpServletResponse resp)
  {
    Cookie[] cookies = req.getCookies();
    if (cookies != null)
      for (Cookie c : cookies)
        if (FAILURE_COOKIE.equals(c.getName()))
        {
          Cookie gone = new Cookie(FAILURE_COOKIE, "");
          gone.setMaxAge(0);
          gone.setPath("/");
          resp.addCookie(gone);
          return c.getValue();
        }
    return req.getParameter("loginFailureCause");
  }
}
