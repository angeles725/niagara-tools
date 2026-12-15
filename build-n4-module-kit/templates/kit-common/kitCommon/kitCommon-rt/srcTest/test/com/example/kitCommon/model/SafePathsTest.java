/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.kitCommon.model;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertTrue;

import org.junit.Test;

/** Pure JUnit test for {@link SafePaths}: redirect targets and asset paths. */
public class SafePathsTest
{
  private static final String ROOT = "/app";
  private static final String HOME = "/app/";

  private static String target(String origin)
  {
    return SafePaths.dashboardTarget(origin, ROOT, HOME);
  }

  @Test
  public void anyOtherOriginLandsOnTheHome()
  {
    for (String o : new String[] { null, "", "/ord?station:|slot:/", "http://elsewhere.invalid/app/", "/application/x" })
      assertEquals(o, HOME, target(o));
  }

  @Test
  public void aPageOfTheApplicationIsKept()
  {
    assertEquals("/app/index.html", target("/app/index.html"));
    assertEquals("/app/index.html?demo=1", target("/app/index.html?demo=1"));
    assertEquals(HOME, target("/app"));
    assertEquals(HOME, target("/app/"));
  }

  @Test
  public void dotSegmentsSlashesEscapesAndControlCharsLandOnTheHome()
  {
    for (String o : new String[] { "/app/../login", "/app//evil.invalid", "/app/\\evil.invalid", "/app/%2e%2e/x",
        "/app/a\r\nSet-Cookie: x=1", "/app/a b" })
      assertEquals(o, HOME, target(o));
  }

  @Test
  public void unsafeAssetPathsAreRecognised()
  {
    for (String p : new String[] { "/a/../x.js", "/../x.js", "/a\\b.js", "/a/%2e%2e/x.js", "/a%2ecss", "//a/b.css" })
      assertTrue(p, SafePaths.isUnsafeAssetPath(p));
  }

  @Test
  public void plainAssetPathsAreNotFlagged()
  {
    for (String p : new String[] { "/app-login/login.css", "/core/auth.min.js", "/a.b/c-d_e.png", "" })
      assertFalse(p, SafePaths.isUnsafeAssetPath(p));
  }
}
