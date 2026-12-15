/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.history.model;

import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link PointBudget}. */
public class PointBudgetTest
{
  @Test
  public void thePointBudgetPicksEvenlyAndKeepsBothEnds()
  {
    assertArrayEquals(new int[] { 0, 1, 2 }, PointBudget.pick(3, 5));
    assertArrayEquals(new int[] { 0, 4, 9 }, PointBudget.pick(10, 3));
    assertArrayEquals(new int[] { 0, 9 }, PointBudget.pick(10, 2));
    assertArrayEquals(new int[] { 0, 9 }, PointBudget.pick(10, 1));   // a budget below two is two
    assertArrayEquals(new int[0], PointBudget.pick(0, 5));
    int[] big = PointBudget.pick(1_000_000, 1000);
    assertEquals(1000, big.length);
    assertEquals(0, big[0]);
    assertEquals(999_999, big[999]);
  }
}
