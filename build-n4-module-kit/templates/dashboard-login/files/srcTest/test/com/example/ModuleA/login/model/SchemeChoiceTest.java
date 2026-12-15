/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.login.model;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertTrue;

import com.example.ModuleA.login.model.LoginView.Inputs;
import com.example.ModuleA.login.model.LoginView.Screen;
import java.util.Arrays;
import java.util.Collections;
import java.util.List;
import org.junit.Test;

/**
 * The first screen after the user name is chosen from the station's configured schemes, never from a per-user
 * lookup, so it is the same for every user name; only a station whose schemes are all digest gets the custom page.
 */
public class SchemeChoiceTest
{
  private static final String DIGEST = "baja:DigestAuthenticationScheme";
  private static final String LDAP = "ldap:LdapAuthenticationScheme";
  private static final String TWO_FACTOR = "gauth:GoogleAuthenticationScheme";

  private static Screen screenFor(String user, List<String> supported)
  {
    return LoginView.screen(SchemeChoice.apply(new Inputs().username(user).secure(true), supported, DIGEST));
  }

  @Test
  public void aDigestOnlyStation_showsThePasswordPageToEveryUserName()
  {
    List<String> digestOnly = Arrays.asList(DIGEST);
    assertEquals(Screen.PASSWORD, screenFor("operator", digestOnly));
    assertEquals(Screen.PASSWORD, screenFor("no-such-user", digestOnly));
  }

  @Test
  public void anUnknownUserAndAKnownDirectoryUser_getTheSameScreen()
  {
    List<String> mixed = Arrays.asList(DIGEST, LDAP);
    Screen known = screenFor("ldap-user", mixed);
    Screen unknown = screenFor("no-such-user", mixed);
    assertEquals(known, unknown);
    assertEquals(Screen.STOCK, known);
    assertEquals(Screen.STOCK, screenFor("operator", mixed));
  }

  @Test
  public void twoFactorAccountsUseTheStockLogin()
  {
    List<String> withTwoFactor = Arrays.asList(DIGEST, TWO_FACTOR);
    Inputs in = SchemeChoice.apply(new Inputs().username("operator").secure(true), withTwoFactor, DIGEST);
    assertTrue("the station has a two-factor scheme", in.twoFactor);
    assertEquals(Screen.STOCK, LoginView.screen(in));
    assertEquals(Screen.STOCK, screenFor("no-such-user", withTwoFactor));
  }

  @Test
  public void aStationWhoseSchemesCannotBeRead_usesTheStockLoginForEveryone()
  {
    assertEquals(Screen.STOCK, screenFor("operator", null));
    assertEquals(Screen.STOCK, screenFor("no-such-user", null));
    assertEquals(Screen.STOCK, screenFor("operator", Collections.<String>emptyList()));
  }

  @Test
  public void aSchemeWithAnotherTypeSpecIsNotDigest()
  {
    assertEquals(Screen.STOCK, screenFor("operator", Arrays.asList("baja:DigestAuthenticationSchemeX")));
    assertEquals(Screen.STOCK, screenFor("operator", Arrays.asList(DIGEST, null)));
  }

  @Test
  public void theUserNameScreenDoesNotDependOnTheSchemes()
  {
    assertEquals(Screen.USERNAME, screenFor(null, Arrays.asList(DIGEST, LDAP)));
    assertEquals(Screen.USERNAME, screenFor("", null));
  }
}
