/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import org.junit.Test;
import static org.junit.Assert.*;

/**
 * Test of {@link ModuleAWrapper}. It needs the embedded library on the test class path: gradle gets it from the
 * `testUberjar` line of ModuleA-rt.gradle.kts, and toolbelt/run-pure-test.sh takes the same jar from ~/.gradle
 * (with --all it prints a SKIP line for this test when the jar is not there yet).
 */
public class ModuleAWrapperTest
{
  @Test
  public void textReadsAStringMember()
  {
    assertEquals("pump", ModuleAWrapper.text("{\"name\":\"pump\"}", "name"));
  }

  @Test
  public void textIsNullForAnAbsentMember()
  {
    assertNull(ModuleAWrapper.text("{\"name\":\"pump\"}", "kind"));
  }

  @Test
  public void textIsNullForAJsonNullMember()
  {
    assertNull(ModuleAWrapper.text("{\"name\":null}", "name"));
  }
}
