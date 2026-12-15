/*
 * Copyright 2026 Angeles. All Rights Reserved.
 */
package com.angeles.RuntimeLab.model;

import org.junit.Test;
import static org.junit.Assert.*;

/** Pure test for {@link Delay}: a lab delay is 0 by default and never more than {@link Delay#MAX_MS}. Zero-Baja. */
public class DelayTest
{
  @Test
  public void zeroAndNegativeMeanNoDelay()
  {
    assertEquals(0, Delay.clamp(0));
    assertEquals(0, Delay.clamp(-5));
  }

  @Test
  public void aValueInRangeIsKept()
  {
    assertEquals(5000, Delay.clamp(5000));
  }

  @Test
  public void aValueAboveTheCeilingIsCut()
  {
    assertEquals(Delay.MAX_MS, Delay.clamp(Integer.MAX_VALUE));
    assertEquals(60000, Delay.MAX_MS);
  }

  @Test
  public void waitingZeroNeverCallsTheSleeper()
  {
    final int[] calls = {0};
    long waited = Delay.await(0, new Delay.Sleeper() { public void sleep(long ms) { calls[0]++; } });
    assertEquals(0L, waited);
    assertEquals(0, calls[0]);
  }

  @Test
  public void waitingSleepsTheClampedTimeOnce()
  {
    final long[] seen = {-1};
    long waited = Delay.await(Integer.MAX_VALUE, new Delay.Sleeper() { public void sleep(long ms) { seen[0] = ms; } });
    assertEquals(60000L, seen[0]);
    assertEquals(60000L, waited);
  }

  @Test
  public void anInterruptedSleepRestoresTheFlagAndStopsEarly()
  {
    long waited = Delay.await(1000, new Delay.Sleeper()
    {
      public void sleep(long ms) throws InterruptedException { throw new InterruptedException("stop"); }
    });
    assertEquals(0L, waited);
    assertTrue(Thread.interrupted()); // reads and clears the flag the helper restored
  }
}
