package com.angeles.NextThermostat.model;

import java.math.BigDecimal;

/** Fixed +/- 1 degree Celsius hysteresis. No equipment commands. */
public final class CoolingDemand {
  public final boolean on;
  public final boolean fault;

  private CoolingDemand(boolean on, boolean fault) {
    this.on = on;
    this.fault = fault;
  }

  public static CoolingDemand evaluate(boolean previous, double temp,
                                       double target, boolean valid) {
    if (!valid || !Double.isFinite(temp) || !Double.isFinite(target)) {
      return new CoolingDemand(false, true);
    }
    // Compare decimal inputs before subtraction can shift an inclusive boundary.
    BigDecimal error = BigDecimal.valueOf(temp).subtract(BigDecimal.valueOf(target));
    boolean on = previous ? error.compareTo(BigDecimal.ONE.negate()) > 0
                          : error.compareTo(BigDecimal.ONE) >= 0;
    return new CoolingDemand(on, false);
  }
}
