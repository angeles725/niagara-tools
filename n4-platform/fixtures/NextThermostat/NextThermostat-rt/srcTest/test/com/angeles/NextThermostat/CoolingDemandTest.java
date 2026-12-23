package test.com.angeles.NextThermostat;

import com.angeles.NextThermostat.model.CoolingDemand;

/** Run with Java 8, independently of Niagara. */
public final class CoolingDemandTest {
  public static void main(String[] args) {
    verify(false, 16.4, 15.4, true, true, false);
    verify(true, 15.4, 16.4, true, false, false);
    verify(false, 16.3, 15.4, true, false, false);
    verify(true, 15.5, 16.4, true, true, false);
    verify(false, 22.0, 22, true, false, false);
    verify(false, 22.9, 22, true, false, false);
    verify(false, 23.0, 22, true, true, false);
    verify(true, 22.0, 22, true, true, false);
    verify(true, 21.1, 22, true, true, false);
    verify(true, 21.0, 22, true, false, false);
    verify(true, 24, 26, true, false, false);
    verify(false, 24, 22, true, true, false);
    verify(true, 24, 22, false, false, true);
    verify(true, Double.NaN, 22, true, false, true);
    verify(true, 24, Double.POSITIVE_INFINITY, true, false, true);
  }

  private static void verify(boolean previous, double temp, double target,
                             boolean valid, boolean expected, boolean fault) {
    CoolingDemand result = CoolingDemand.evaluate(previous, temp, target, valid);
    if (result.on != expected || result.fault != fault) {
      throw new AssertionError("previous=" + previous + ", temp=" + temp
          + ", target=" + target + ", valid=" + valid);
    }
  }
}
