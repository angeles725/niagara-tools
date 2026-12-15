/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link RangeRule}; run it with {@code toolbelt/run-pure-test.sh}. */
public class RangeRuleTest
{
  @Test
  public void aLowBelowTheHighIsLegal()
  {
    assertNull(RangeRule.check(0d, 100d));
    assertNull(RangeRule.check(-40.5d, -0.5d));
  }

  @Test
  public void equalBoundsAreLegal()
  {
    assertNull(RangeRule.check(20d, 20d));
  }

  @Test
  public void aLowAboveTheHighIsRefused()
  {
    assertEquals(RangeRule.LOW_ABOVE_HIGH, RangeRule.check(100.5d, 100d));
    assertEquals(RangeRule.LOW_ABOVE_HIGH, RangeRule.check(0d, -1d));
  }

  @Test
  public void aBoundThatIsNotANumberIsRefused()
  {
    assertEquals(RangeRule.NOT_FINITE, RangeRule.check(Double.NaN, 1d));
    assertEquals(RangeRule.NOT_FINITE, RangeRule.check(1d, Double.NaN));
  }

  @Test
  public void anInfiniteBoundIsRefusedEvenWhenTheOrderIsRight()
  {
    assertEquals(RangeRule.NOT_FINITE, RangeRule.check(Double.NEGATIVE_INFINITY, 0d));
    assertEquals(RangeRule.NOT_FINITE, RangeRule.check(0d, Double.POSITIVE_INFINITY));
  }
}
