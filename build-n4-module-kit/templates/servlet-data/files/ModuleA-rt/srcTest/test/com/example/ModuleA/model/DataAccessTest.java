/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import org.junit.Test;
import static org.junit.Assert.*;
import static com.example.ModuleA.model.DataAccess.Verdict.*;

/** Pure JUnit test for {@link DataAccess}: who may read what, and the HTTP status each answer has. */
public class DataAccessTest
{
  @Test
  public void aReadNeedsAUserAndAReadableTarget()
  {
    assertEquals(OK, DataAccess.read(true, true, true));
    assertEquals(NO_USER, DataAccess.read(false, true, true));
    assertEquals(NOT_FOUND, DataAccess.read(true, false, true));
    assertEquals(NOT_FOUND, DataAccess.read(true, true, false));
  }

  @Test
  public void noUserIsAnsweredBeforeAnythingAboutTheTargetIsSaid()
  {
    assertEquals(NO_USER, DataAccess.read(false, false, false));
  }

  @Test
  public void aTargetTheCallerCannotReadLooksLikeOneThatIsNotThere()
  {
    assertEquals(DataAccess.read(true, false, false), DataAccess.read(true, true, false));
  }

  @Test
  public void aLostSessionIs401NotARedirectAndNotAPageOfHtml()
  {
    assertEquals(401, DataAccess.status(NO_USER));
    assertEquals(404, DataAccess.status(NOT_FOUND));
    assertEquals(200, DataAccess.status(OK));
    assertEquals("session", DataAccess.code(NO_USER));
    assertEquals("not-found", DataAccess.code(NOT_FOUND));
    assertEquals("ok", DataAccess.code(OK));
  }
}
