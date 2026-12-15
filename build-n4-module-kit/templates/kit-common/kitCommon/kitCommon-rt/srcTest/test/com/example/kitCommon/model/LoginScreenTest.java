/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.kitCommon.model;

import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertTrue;

import java.util.Arrays;
import java.util.Collections;
import org.junit.Test;

/** Pure JUnit test for {@link LoginScreen}: the choice reads the station's schemes, never a user. */
public class LoginScreenTest
{
  private static final String DIGEST = "baja:DigestAuthenticationScheme";
  private static final String LDAP = "ldap:LdapAuthenticationScheme";

  @Test
  public void aDigestOnlyStationUsesThePasswordPage()
  {
    assertTrue(LoginScreen.digestOnly(Arrays.asList(DIGEST), DIGEST));
  }

  @Test
  public void anyOtherSchemeMeansTheStockPage()
  {
    assertFalse(LoginScreen.digestOnly(Arrays.asList(DIGEST, LDAP), DIGEST));
    assertFalse(LoginScreen.digestOnly(Arrays.asList(DIGEST, null), DIGEST));
    assertFalse(LoginScreen.digestOnly(Arrays.asList("baja:DigestAuthenticationSchemeX"), DIGEST));
  }

  @Test
  public void schemesThatCannotBeReadMeanTheStockPage()
  {
    assertFalse(LoginScreen.digestOnly(null, DIGEST));
    assertFalse(LoginScreen.digestOnly(Collections.<String>emptyList(), DIGEST));
    assertFalse(LoginScreen.digestOnly(Arrays.asList(DIGEST), null));
  }

  @Test
  public void twoFactorIsDetectedFromTheSchemeList()
  {
    assertTrue(LoginScreen.twoFactor(Arrays.asList(DIGEST, LoginScreen.TWO_FACTOR)));
    assertFalse(LoginScreen.twoFactor(Arrays.asList(DIGEST, LDAP)));
    assertFalse(LoginScreen.twoFactor(null));
  }
}
