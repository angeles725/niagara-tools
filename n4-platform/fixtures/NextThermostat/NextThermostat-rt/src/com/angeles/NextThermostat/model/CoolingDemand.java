package com.angeles.NextThermostat.model;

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
    double error = temp - target;
    return new CoolingDemand(previous ? error > -1.0 : error >= 1.0, false);
  }
}
