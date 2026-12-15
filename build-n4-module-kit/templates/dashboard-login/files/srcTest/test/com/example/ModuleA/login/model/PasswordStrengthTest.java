/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.login.model;

import static org.junit.Assert.assertEquals;

import org.junit.Test;

/** The forced-change screen's strength rules as JSON, built from the plain DTO with no Baja class. */
public class PasswordStrengthTest
{
  @Test
  public void jsonNamesEverySixRuleInTheOrderTheLoginScriptReads()
  {
    PasswordStrength s = new PasswordStrength(8, 1, 2, 3, 4, 64);
    assertEquals("{\"minimumLength\":8,\"minimumUpperCase\":1,\"minimumLowerCase\":2,\"minimumDigits\":3,"
        + "\"minimumSpecial\":4,\"maximumLength\":64}", PasswordStrength.json(s));
  }

  @Test
  public void aSchemeWithNoStrengthRulesIsAnEmptyObject()
  {
    assertEquals("{}", PasswordStrength.json(null));
  }

  @Test
  public void zeroRulesAreKeptNotDropped()
  {
    assertEquals("{\"minimumLength\":0,\"minimumUpperCase\":0,\"minimumLowerCase\":0,\"minimumDigits\":0,"
        + "\"minimumSpecial\":0,\"maximumLength\":0}", PasswordStrength.json(new PasswordStrength(0, 0, 0, 0, 0, 0)));
  }
}
