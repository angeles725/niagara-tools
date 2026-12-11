/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.setup.model;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertTrue;

import java.util.Arrays;
import java.util.Collections;
import org.junit.Test;

/** AutoSetup — the rules of what BModuleAService adds at station start when its autoSetup slot is true. */
public class AutoSetupTest
{
  @Test
  public void bothClassesWhenNoneExists()
  {
    assertEquals(Arrays.asList("ModuleA_Warning", "ModuleA_Alarm"),
        AutoSetup.classesToCreate(true, true, Collections.<String>emptyList()));
    assertEquals(AutoSetup.CLASSES, AutoSetup.classesToCreate(true, true, null));
  }

  @Test
  public void onlyTheMissingClass()
  {
    assertEquals(Collections.singletonList("ModuleA_Alarm"),
        AutoSetup.classesToCreate(true, true, Arrays.asList("defaultAlarmClass", "ModuleA_Warning")));
    assertTrue(AutoSetup.classesToCreate(true, true, AutoSetup.CLASSES).isEmpty());
  }

  @Test
  public void noClassesWhenOffOrNoAlarmService()
  {
    assertTrue(AutoSetup.classesToCreate(false, true, null).isEmpty());
    assertTrue(AutoSetup.classesToCreate(true, false, null).isEmpty());
    assertTrue(AutoSetup.classesToCreate(false, false, null).isEmpty());
  }

  @Test
  public void namesMatchCase()
  {
    // a class named in another case is another class for the alarm service: it is created
    assertEquals(AutoSetup.CLASSES,
        AutoSetup.classesToCreate(true, true, Arrays.asList("modulea_alarm", "MODULEA_WARNING")));
  }

  @Test
  public void servletOnlyWhenTheTypeIsKnownNoneExistsAndTheNameIsFree()
  {
    assertTrue(AutoSetup.addServlet(true, true, 0, false));
    assertFalse(AutoSetup.addServlet(false, true, 0, false));  // autoSetup off
    assertFalse(AutoSetup.addServlet(true, false, 0, false));  // the -ux jar is not installed
    assertFalse(AutoSetup.addServlet(true, true, 0, true));    // the slot name is taken
  }

  @Test
  public void neverWhenAServletExistsAnywhere()
  {
    // instances counts the whole component tree, one placed inside another component included
    assertFalse(AutoSetup.addServlet(true, true, 1, false));
    assertFalse(AutoSetup.addServlet(true, true, 2, false));
  }

  @Test
  public void servletSpecNamesTheUxModulesServlet()
  {
    assertEquals("ModuleA:ModuleAServlet", AutoSetup.SERVLET_TYPE);
    assertEquals("ModuleAServlet", AutoSetup.SERVLET_NAME);
  }

  @Test
  public void appendIndexIsTheNextFreeCell()
  {
    assertEquals(0, AutoSetup.appendIndex(0));
    assertEquals(4, AutoSetup.appendIndex(4));
    assertEquals(0, AutoSetup.appendIndex(-1));
  }
}
