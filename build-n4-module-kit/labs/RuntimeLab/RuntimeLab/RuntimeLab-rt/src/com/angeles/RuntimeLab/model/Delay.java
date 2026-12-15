/*
 * Copyright 2026 Angeles. All Rights Reserved.
 */
package com.angeles.RuntimeLab.model;

/**
 * Delay — the wait a lab component imposes on its own thread. The default is 0, so an idle lab component never
 * blocks anything; a value is cut to {@link #MAX_MS}, so a mistyped slot cannot park a station thread for hours.
 * Zero-Baja (unit-tested with run-pure-test.sh).
 */
public final class Delay
{
  /** The longest wait a lab component accepts, in milliseconds. */
  public static final int MAX_MS = 60000;

  /** What sleeps: {@link Thread#sleep} in the module, a recorder in a test. */
  public interface Sleeper
  {
    void sleep(long ms) throws InterruptedException;
  }

  private Delay() {}

  /** {@code ms} cut to 0..{@link #MAX_MS}. */
  public static int clamp(int ms)
  {
    return Math.max(0, Math.min(ms, MAX_MS));
  }

  /** Sleeps the clamped time once; returns the milliseconds waited, 0 when it was 0 or interrupted. */
  public static long await(int ms, Sleeper sleeper)
  {
    int wait = clamp(ms);
    if (wait == 0) return 0L;
    try
    {
      sleeper.sleep(wait);
      return wait;
    }
    catch (InterruptedException e)
    {
      Thread.currentThread().interrupt();
      return 0L;
    }
  }

  /** {@link #await(int, Sleeper)} on the real clock. */
  public static long await(int ms)
  {
    return await(ms, new Sleeper()
    {
      @Override
      public void sleep(long millis) throws InterruptedException
      {
        Thread.sleep(millis);
      }
    });
  }
}
