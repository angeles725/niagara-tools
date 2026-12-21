/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.history.model;

import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link SeriesBuilder}. */
public class SeriesBuilderTest
{
  private static final long MIN = 60_000L;
  private static final RollupPlan RAW = RollupPlan.choose(MIN, 1, 1000);

  @Test
  public void aNewestFirstReadIsAnsweredOldestFirst()
  {
    SeriesBuilder b = new SeriesBuilder(RAW, 1000, 100);
    b.add(20L, 2.5);
    b.add(10L, 1.5);
    SeriesBuilder.Series s = b.finish();
    assertArrayEquals(new long[] { 10L, 20L }, s.times);
    assertArrayEquals(new double[] { 1.5, 2.5 }, s.values, 0.0);
    assertEquals(2, s.records);
    assertEquals(0L, s.rollupMs);
    assertFalse(s.truncated);
  }

  @Test
  public void aRollupFoldsEachBucketToItsMeanAtTheBucketStart()
  {
    RollupPlan plan = RollupPlan.choose(60 * MIN, 5000, 20); // an interval above one minute
    long step = plan.intervalMs();
    assertTrue(step > MIN);
    SeriesBuilder b = new SeriesBuilder(plan, 20, 1000);
    b.add(3 * step, 4.0);                       // the bucket in between holds no record: no point
    b.add(step + 2, 20.0);
    b.add(step + 1, 10.0);
    SeriesBuilder.Series s = b.finish();
    assertArrayEquals(new long[] { step, 3 * step }, s.times);
    assertArrayEquals(new double[] { 15.0, 4.0 }, s.values, 0.0);
    assertEquals(step, s.rollupMs);
    assertEquals(3, s.records);
  }

  @Test
  public void aValueJsonCannotCarryIsSkippedAndCounted()
  {
    SeriesBuilder b = new SeriesBuilder(RAW, 1000, 100);
    b.add(3L, 7.0);
    b.add(2L, Double.POSITIVE_INFINITY);
    b.add(1L, Double.NaN);
    SeriesBuilder.Series s = b.finish();
    assertArrayEquals(new long[] { 3L }, s.times);
    assertEquals(2, s.skipped);
    assertEquals(3, s.records);
  }

  @Test
  public void theRecordCapKeepsTheNewestRecordsAndSaysSo()
  {
    SeriesBuilder b = new SeriesBuilder(RAW, 1000, 3);
    for (long t = 8L; t > 5L; t--) assertTrue(b.add(t, t));
    assertFalse(b.add(5L, 5.0));                // the reader stops here: the cap also bounds the read
    SeriesBuilder.Series s = b.finish();
    assertArrayEquals(new long[] { 6L, 7L, 8L }, s.times);
    assertArrayEquals(new double[] { 6.0, 7.0, 8.0 }, s.values, 0.0);
    assertEquals(3, s.records);
    assertTrue(s.truncated);
  }

  @Test
  public void aSeriesWithinTheCapIsNotTruncated()
  {
    SeriesBuilder b = new SeriesBuilder(RAW, 1000, 3);
    b.add(3L, 3.0);
    b.add(2L, 2.0);
    b.add(1L, 1.0);
    assertFalse(b.finish().truncated);
  }

  @Test
  public void aRawReadThatTheEstimateUnderCountedIsThinnedToTheBudget()
  {
    SeriesBuilder b = new SeriesBuilder(RAW, 5, 100);
    for (int i = 19; i >= 0; i--) b.add(i, i);
    SeriesBuilder.Series s = b.finish();
    assertEquals(5, s.times.length);
    assertEquals(5, s.values.length);
    assertEquals(0L, s.times[0]);               // the first and the last point stay
    assertEquals(19L, s.times[4]);
    for (int i = 1; i < 5; i++) assertTrue(s.times[i] > s.times[i - 1]);
    assertEquals(20, s.records);
  }
}
