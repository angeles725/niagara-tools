package com.angeles.NextProbe;

import java.util.logging.Logger;
import javax.baja.sys.Sys;

/** Checks the generated getters on an unmounted component in the Niagara runtime. */
public final class NextProbeCheck
{
  private NextProbeCheck() {}

  public static void main(String[] args)
  {
    BNextProbe probe = new BNextProbe();
    if (Sys.getType("NextProbe:NextProbe") != probe.getType())
      throw new AssertionError("Unexpected registered type for NextProbe");
    check(0, 32, probe.getFahrenheitAtZeroC());
    check(100, 212, probe.getFahrenheitAtHundredC());
    Logger.getLogger("NextProbe").info("NextProbe PASS: 0 C -> 32 F; 100 C -> 212 F");
  }

  private static void check(int celsius, int expected, double actual)
  {
    if (!Double.isFinite(actual) || Math.abs(actual - expected) > 1e-6)
      throw new AssertionError(celsius + " C: expected " + expected + " F, got " + actual + " F");
  }
}
