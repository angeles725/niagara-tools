/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link Limit}. */
public class LimitTest
{
  @Test
  public void aValueIsMovedIntoTheRange()
  {
    assertEquals(0.0, Limit.clamp(-1.0, 0.0, 10.0), 0.0);
    assertEquals(5.0, Limit.clamp(5.0, 0.0, 10.0), 0.0);
    assertEquals(10.0, Limit.clamp(11.0, 0.0, 10.0), 0.0);
    assertTrue(Double.isNaN(Limit.clamp(Double.NaN, 0.0, 10.0)));
  }

  @Test(expected = IllegalArgumentException.class)
  public void aMinAboveMaxIsRefused()
  {
    Limit.clamp(1.0, 10.0, 0.0);
  }
}
