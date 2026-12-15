/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.login.model;

/**
 * PasswordStrength — the station's password rules as plain numbers, so the forced-change screen's JSON is built and
 * tested without a Baja class. {@code LoginRequest.strengthOf} reads them from the user's scheme; {@link #json} is
 * what {@code LoginPage.Model.strengthJson} takes. Pure Java 8.
 */
public final class PasswordStrength
{
  public final int minimumLength;
  public final int minimumUpperCase;
  public final int minimumLowerCase;
  public final int minimumDigits;
  public final int minimumSpecial;
  public final int maximumLength;

  public PasswordStrength(int minimumLength, int minimumUpperCase, int minimumLowerCase, int minimumDigits,
      int minimumSpecial, int maximumLength)
  {
    this.minimumLength = minimumLength;
    this.minimumUpperCase = minimumUpperCase;
    this.minimumLowerCase = minimumLowerCase;
    this.minimumDigits = minimumDigits;
    this.minimumSpecial = minimumSpecial;
    this.maximumLength = maximumLength;
  }

  /** The rules as the JSON object {@code login.js} reads; {@code {}} when the scheme has none ({@code s} is null). */
  public static String json(PasswordStrength s)
  {
    if (s == null) return "{}";
    return "{\"minimumLength\":" + s.minimumLength + ",\"minimumUpperCase\":" + s.minimumUpperCase
        + ",\"minimumLowerCase\":" + s.minimumLowerCase + ",\"minimumDigits\":" + s.minimumDigits
        + ",\"minimumSpecial\":" + s.minimumSpecial + ",\"maximumLength\":" + s.maximumLength + "}";
  }
}
