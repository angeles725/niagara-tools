package com.angeles.NextThermostat;

import com.angeles.NextThermostat.model.CoolingDemand;
import javax.baja.nre.annotations.Facet;
import javax.baja.nre.annotations.NiagaraProperty;
import javax.baja.nre.annotations.NiagaraType;
import javax.baja.status.BStatus;
import javax.baja.status.BStatusBoolean;
import javax.baja.status.BStatusNumeric;
import javax.baja.sys.BComponent;
import javax.baja.sys.BFacets;
import javax.baja.sys.Context;
import javax.baja.sys.Flags;
import javax.baja.sys.Property;
import javax.baja.sys.Sys;
import javax.baja.sys.Type;
import javax.baja.units.BUnit;

/** Simulated cooling demand from two linked numeric inputs in degrees Celsius. */
@NiagaraType
@NiagaraProperty(
  name = "temperature",
  type = "BStatusNumeric",
  defaultValue = "new BStatusNumeric(22.0)",
  flags = Flags.SUMMARY,
  facets = @Facet("BFacets.makeNumeric(BUnit.getUnit(\"celsius\"), 1)")
)
@NiagaraProperty(
  name = "setpoint",
  type = "BStatusNumeric",
  defaultValue = "new BStatusNumeric(22.0)",
  flags = Flags.SUMMARY,
  facets = @Facet("BFacets.makeNumeric(BUnit.getUnit(\"celsius\"), 1)")
)
@NiagaraProperty(
  name = "out",
  type = "BStatusBoolean",
  defaultValue = "new BStatusBoolean(false)",
  flags = Flags.READONLY | Flags.TRANSIENT | Flags.SUMMARY
)
public class BNextThermostat extends BComponent {
//region /*+ ------------ BEGIN BAJA AUTO GENERATED CODE ------------ +*/
//@formatter:off
/*@ $com.angeles.NextThermostat.BNextThermostat(2109753759)1.0$ @*/
/* Generated Sat Dec 19 16:37:02 CST 2026 by Slot-o-Matic (c) Tridium, Inc. 2012-2026 */

  //region Property "temperature"

  /**
   * Slot for the {@code temperature} property.
   * @see #getTemperature
   * @see #setTemperature
   */
  public static final Property temperature = newProperty(Flags.SUMMARY, new BStatusNumeric(22.0), BFacets.makeNumeric(BUnit.getUnit("celsius"), 1));

  /**
   * Get the {@code temperature} property.
   * @see #temperature
   */
  public BStatusNumeric getTemperature() { return (BStatusNumeric)get(temperature); }

  /**
   * Set the {@code temperature} property.
   * @see #temperature
   */
  public void setTemperature(BStatusNumeric v) { set(temperature, v, null); }

  //endregion Property "temperature"

  //region Property "setpoint"

  /**
   * Slot for the {@code setpoint} property.
   * @see #getSetpoint
   * @see #setSetpoint
   */
  public static final Property setpoint = newProperty(Flags.SUMMARY, new BStatusNumeric(22.0), BFacets.makeNumeric(BUnit.getUnit("celsius"), 1));

  /**
   * Get the {@code setpoint} property.
   * @see #setpoint
   */
  public BStatusNumeric getSetpoint() { return (BStatusNumeric)get(setpoint); }

  /**
   * Set the {@code setpoint} property.
   * @see #setpoint
   */
  public void setSetpoint(BStatusNumeric v) { set(setpoint, v, null); }

  //endregion Property "setpoint"

  //region Property "out"

  /**
   * Slot for the {@code out} property.
   * @see #getOut
   * @see #setOut
   */
  public static final Property out = newProperty(Flags.READONLY | Flags.TRANSIENT | Flags.SUMMARY, new BStatusBoolean(false), null);

  /**
   * Get the {@code out} property.
   * @see #out
   */
  public BStatusBoolean getOut() { return (BStatusBoolean)get(out); }

  /**
   * Set the {@code out} property.
   * @see #out
   */
  public void setOut(BStatusBoolean v) { set(out, v, null); }

  //endregion Property "out"

  //region Type

  @Override
  public Type getType() { return TYPE; }
  public static final Type TYPE = Sys.loadType(BNextThermostat.class);

  //endregion Type

//@formatter:on
//endregion /*+ ------------ END BAJA AUTO GENERATED CODE -------------- +*/
  @Override
  public void started() throws Exception {
    super.started();
    updateDemand();
  }

  @Override
  public void changed(Property property, Context context) {
    super.changed(property, context);
    if (isRunning() && (property == temperature || property == setpoint)) {
      updateDemand();
    }
  }

  private void updateDemand() {
    BStatusNumeric sample = getTemperature();
    BStatusNumeric target = getSetpoint();
    CoolingDemand demand = CoolingDemand.evaluate(getOut().getValue(),
        sample.getValue(), target.getValue(),
        sample.getStatus().isValid() && target.getStatus().isValid());
    setOut(new BStatusBoolean(demand.on, demand.fault ? BStatus.fault : BStatus.ok));
  }
}
