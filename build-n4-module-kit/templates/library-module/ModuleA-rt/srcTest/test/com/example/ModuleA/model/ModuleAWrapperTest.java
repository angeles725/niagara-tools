/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import org.junit.Test;
import static org.junit.Assert.*;

/**
 * Test of {@link ModuleAWrapper}. It needs the embedded library on the test class path (the `testUberjar` line of
 * ModuleA-rt.gradle.kts), so it runs under niagaraTest, not under toolbelt/run-pure-test.sh, which has JUnit only.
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
}
