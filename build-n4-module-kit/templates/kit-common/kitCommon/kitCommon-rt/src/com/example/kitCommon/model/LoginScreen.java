/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.kitCommon.model;

import java.util.Collection;

/**
 * LoginScreen — whether a module's own login page may draw the password step, decided from the station's
 * configured authentication schemes and never from a lookup of the requested user, so the first screen after the
 * user name is the same for every name. The scheme types are the {@code module:Type} text of
 * {@code BAuthenticationService.getSupportedSchemes()}. Pure Java.
 * - every configured scheme is digest: the page speaks it, so the password step is the module's own;
 * - any other scheme is configured, or the list cannot be read: Niagara's own page renders for every name;
 * - the two-factor scheme is configured: Niagara's own page renders too ({@link #twoFactor}).
 */
public final class LoginScreen
{
  /** The Google Authenticator (two-factor) scheme, as Niagara names its type. */
  public static final String TWO_FACTOR = "gauth:GoogleAuthenticationScheme";

  private LoginScreen() {}

  /** True when the list is readable, not empty, and every entry is exactly the digest scheme's type spec. */
  public static boolean digestOnly(Collection<String> supported, String digestSpec)
  {
    if (supported == null || supported.isEmpty() || digestSpec == null) return false;
    for (String spec : supported)
      if (!digestSpec.equals(spec)) return false;
    return true;
  }

  /** True when the two-factor scheme is among the configured ones. */
  public static boolean twoFactor(Collection<String> supported)
  {
    return supported != null && supported.contains(TWO_FACTOR);
  }
}
