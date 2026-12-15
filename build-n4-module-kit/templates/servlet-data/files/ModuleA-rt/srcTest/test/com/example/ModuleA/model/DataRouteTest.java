/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link DataRoute}: the mount name and the routes of the servlet. */
public class DataRouteTest
{
  @Test
  public void theMountFollowsTheModuleNameInLowerCase()
  {
    assertEquals("moduleadata", DataRoute.mount("ModuleA"));
    assertEquals("coldboxdata", DataRoute.mount("ColdBox"));
    assertEquals("data", DataRoute.mount(null));
  }

  @Test
  public void onlyThePointsRouteIsServed()
  {
    assertEquals(DataRoute.Route.POINTS, DataRoute.route("/points"));
    assertEquals(DataRoute.Route.POINTS, DataRoute.route("/points/"));
    for (String other : new String[] { null, "", "/", "/point", "/points/x", "/Points", "/../points", "points" })
      assertEquals("path " + other, DataRoute.Route.NOT_FOUND, DataRoute.route(other));
  }
}
