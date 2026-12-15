/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import org.junit.Test;
import static org.junit.Assert.*;
import static com.example.ModuleA.model.RpcAccess.Verdict.*;

/** Pure JUnit test for {@link RpcAccess}: every permission decision of the endpoint, with no station. */
public class RpcAccessTest
{
  @Test
  public void aReadNeedsAUserAndAReadableTarget()
  {
    assertEquals(OK, RpcAccess.read(true, true, true));
    assertEquals(NO_USER, RpcAccess.read(false, true, true));
    assertEquals(NOT_FOUND, RpcAccess.read(true, false, true));
    assertEquals(NOT_FOUND, RpcAccess.read(true, true, false));
  }

  @Test
  public void aMissingUserIsRefusedBeforeAnythingAboutTheTargetIsSaid()
  {
    assertEquals(NO_USER, RpcAccess.read(false, false, false));
    assertEquals(NO_USER, RpcAccess.write(false, false, false, false, false));
  }

  @Test
  public void aTargetTheCallerCannotReadLooksLikeOneThatIsNotThere()
  {
    assertEquals(RpcAccess.read(true, false, false), RpcAccess.read(true, true, false));
    assertEquals(NOT_FOUND, RpcAccess.write(true, true, false, true, true));
  }

  @Test
  public void aWriteNeedsWritePermissionOnTheTargetAndAnOperatorSlot()
  {
    assertEquals(OK, RpcAccess.write(true, true, true, true, true));
    assertEquals(FORBIDDEN, RpcAccess.write(true, true, true, false, true));
    assertEquals(NOT_OPERATOR_SLOT, RpcAccess.write(true, true, true, true, false));
    assertEquals(NOT_FOUND, RpcAccess.write(true, false, true, true, true));
  }

  @Test
  public void codesAreStableWordsAndPermissionRefusalsAreTold()
  {
    assertEquals("ok", RpcAccess.code(OK));
    assertEquals("no-user", RpcAccess.code(NO_USER));
    assertEquals("not-found", RpcAccess.code(NOT_FOUND));
    assertEquals("forbidden", RpcAccess.code(FORBIDDEN));
    assertEquals("not-operator-slot", RpcAccess.code(NOT_OPERATOR_SLOT));
    assertTrue(RpcAccess.isPermissionRefusal(NO_USER));
    assertTrue(RpcAccess.isPermissionRefusal(FORBIDDEN));
    assertFalse(RpcAccess.isPermissionRefusal(NOT_FOUND));
    assertFalse(RpcAccess.isPermissionRefusal(NOT_OPERATOR_SLOT));
    assertFalse(RpcAccess.isPermissionRefusal(OK));
  }
}
