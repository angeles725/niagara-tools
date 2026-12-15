/*
 * Copyright 2026 Angeles. All Rights Reserved.
 */
package com.angeles.RuntimeLab.model;

import org.junit.Test;
import static org.junit.Assert.*;

/** Pure test for {@link ValueLog}: the values an action saw, in arrival order, bounded. Zero-Baja. */
public class ValueLogTest
{
  @Test
  public void theFirstValueIsTheWholeLog()
  {
    assertEquals("1", ValueLog.append("", 1, 8));
  }

  @Test
  public void valuesKeepArrivalOrderWithACommaAndNoCoalescing()
  {
    assertEquals("1,2,2", ValueLog.append(ValueLog.append("1", 2, 8), 2, 8));
  }

  @Test
  public void aFullLogDropsItsOldestValue()
  {
    assertEquals("2,3", ValueLog.append("1,2", 3, 2));
  }

  @Test
  public void aNullLogIsEmpty()
  {
    assertEquals("5", ValueLog.append(null, 5, 8));
  }

  @Test
  public void negativeValuesAreKept()
  {
    assertEquals("1,-4", ValueLog.append("1", -4, 8));
  }

  @Test
  public void countsTheEntries()
  {
    assertEquals(0, ValueLog.count(""));
    assertEquals(0, ValueLog.count(null));
    assertEquals(3, ValueLog.count("1,2,3"));
  }
}
