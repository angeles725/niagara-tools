/*
 * Copyright 2026 Angeles. All Rights Reserved.
 */
package com.angeles.MinimalPan.model;

/**
 * MinimalPanLogic — zero-Baja, zero-external-dependency pure decision class.
 *
 * <p>Extracts the interval-validity guard from BMinimalPan.arm() so the
 * rule can be tested standalone with JUnit without a running station or dev license.
 * This is the B790 §build-verify.md §Unit-tests pattern:
 * "extract the control decision into a ZERO-Baja pure class and run it standalone."</p>
 *
 * [ev: build-verify.md §Unit tests; retro rt-hardening #5]
 */
public final class MinimalPanLogic
{
  private MinimalPanLogic() {}

  /**
   * Returns {@code true} when {@code millis} is a positive, scheduleable interval.
   *
   * <p>Zero or negative values would cause {@code Clock.schedulePeriodically} to fire
   * immediately and/or loop at CPU speed — both are defects. The guard in
   * BMinimalPan.arm() delegates here so this contract is testable without Baja.</p>
   *
   * @param millis interval in milliseconds (from {@code BRelTime.getMillis()})
   * @return true when millis &gt; 0
   */
  public static boolean isValidInterval(long millis)
  {
    return millis > 0L;
  }

  /**
   * Returns the new maximum cycle time in milliseconds: {@code cycleMs} when it is larger than
   * {@code previousMax}, else {@code previousMax}.
   *
   * <p>The first cycle after a start sets it, because the transient {@code maxCycleMs} slot starts at 0. The tick
   * in BMinimalPan.recordCycle() delegates here so the rule is testable without Baja.</p>
   *
   * @param previousMax the slot's current value (0 before the first cycle)
   * @param cycleMs     the duration of the cycle just run
   * @return the larger of the two
   */
  public static long maxCycle(long previousMax, long cycleMs)
  {
    return cycleMs > previousMax ? cycleMs : previousMax;
  }
}
