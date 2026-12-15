/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.history.model;

import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link RollupPlan}. */
public class RollupPlanTest
{
  private static final long H = 3_600_000L;

  @Test
  public void anEmptyHistoryHasNoPointsInAnyWindow()
  {
    assertEquals(0, RollupPlan.estimate(0, 0L, 0L, 0L, 10 * H));
    assertEquals(0, RollupPlan.estimate(-5, 0L, H, 0L, H));
  }

  @Test
  public void aWindowInsideTheDataTakesItsShareOfTheRecords()
  {
    // 1000 records over 10 h: a 1 h window inside holds about 100
    assertEquals(100, RollupPlan.estimate(1000, 0L, 10 * H, 2 * H, 3 * H));
    // a window wider than the data holds all of it
    assertEquals(1000, RollupPlan.estimate(1000, 2 * H, 12 * H, 0L, 20 * H));
    // a window that overlaps the end holds the overlap's share
    assertEquals(500, RollupPlan.estimate(1000, 0L, 10 * H, 5 * H, 15 * H));
  }

  @Test
  public void aWindowOutsideTheDataHoldsNothing()
  {
    assertEquals(0, RollupPlan.estimate(1000, 0L, 10 * H, 11 * H, 12 * H));
    assertEquals(0, RollupPlan.estimate(1000, 5 * H, 10 * H, 0L, 4 * H));
  }

  @Test
  public void oneInstantOfDataIsAllInOrNothing()
  {
    assertEquals(7, RollupPlan.estimate(7, 5 * H, 5 * H, 4 * H, 6 * H));
    assertEquals(0, RollupPlan.estimate(7, 5 * H, 5 * H, 6 * H, 7 * H));
  }

  @Test
  public void theEstimateNeverOverflowsOnAHugeHistory()
  {
    long e = RollupPlan.estimate(Integer.MAX_VALUE, 0L, 4_000_000_000_000L, 0L, 3_999_999_999_999L);
    assertTrue(e > 0 && e <= Integer.MAX_VALUE);
  }

  @Test
  public void withinTheBudgetTheReadIsRaw()
  {
    RollupPlan p = RollupPlan.choose(24 * H, 1000, 1000);
    assertFalse(p.isRollup());
    assertEquals(0L, p.intervalMs());
  }

  @Test
  public void aboveTheBudgetTheReadIsRolledUpToAtMostTheBudgetBuckets()
  {
    RollupPlan p = RollupPlan.choose(24 * H, 1001, 1000);
    assertTrue(p.isRollup());
    // the smallest step with at most 1000 buckets over 24 h: 1 min makes 1441, 5 min makes 289
    assertEquals(300_000L, p.intervalMs());
    assertTrue(24 * H / p.intervalMs() <= 1000);
  }

  @Test
  public void everyRangeAndBudgetGivesAtMostTheBudgetBuckets()
  {
    long[] spans = { H, 6 * H, 24 * H, 7 * 24 * H, 30 * 24 * H };
    for (long span : spans)
      for (int budget : new int[] { 2, 10, 300, 1000, 5000 }) {
        RollupPlan p = RollupPlan.choose(span, Integer.MAX_VALUE, budget);
        assertTrue(p.isRollup());
        long buckets = (span + p.intervalMs() - 1) / p.intervalMs() + 1; // an unaligned window touches one more
        assertTrue(span + "/" + budget + " -> " + buckets, buckets <= budget);
      }
  }

  @Test
  public void aBudgetBelowTwoIsRaisedToTwo()
  {
    assertTrue(RollupPlan.choose(H, 100, 0).isRollup());
    assertEquals(H, RollupPlan.choose(H, 100, 0).intervalMs());
  }
}
