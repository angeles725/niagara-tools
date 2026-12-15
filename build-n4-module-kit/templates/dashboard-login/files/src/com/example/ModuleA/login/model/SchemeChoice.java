/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.login.model;

import java.util.Collection;

/**
 * SchemeChoice — whether this page may draw the password step, decided from the station's configured
 * authentication schemes and never from a lookup of the requested user. The choice is therefore the same for every
 * user name, so the first screen after the name does not depend on whether that name exists.
 * - every configured scheme is digest: the page speaks it, so the password step is ours;
 * - any other scheme is configured (LDAP, single sign-on and similar) or the list cannot be read: Niagara's own
 *   page renders for every user name (a user of such a scheme could not sign in through SCRAM and
 *   /j_security_check without a password post);
 * - the two-factor scheme is configured: {@code twoFactor} is set too, and the stock login renders.
 * The scheme types are the {@code module:Type} text of {@code BAuthenticationService.getSupportedSchemes()}. Pure Java.
 */
public final class SchemeChoice
{
  /** The Google Authenticator (two-factor) scheme, as Niagara names its type. */
  static final String TWO_FACTOR = "gauth:GoogleAuthenticationScheme";

  private SchemeChoice() {}

  /** Sets {@code digest} and {@code twoFactor} on the inputs from the station's scheme types; returns them. */
  public static LoginView.Inputs apply(LoginView.Inputs in, Collection<String> supported, String digestSpec)
  {
    boolean digestOnly = supported != null && !supported.isEmpty() && digestSpec != null;
    boolean twoFactor = false;
    if (supported != null)
      for (String spec : supported)
      {
        if (!isDigest(digestSpec, spec)) digestOnly = false;
        if (TWO_FACTOR.equals(spec)) twoFactor = true;
      }
    return in.digest(digestOnly).twoFactor(twoFactor);
  }

  private static boolean isDigest(String digestSpec, String spec)
  {
    return digestSpec != null && digestSpec.equals(spec);
  }
}
