package com.angeles.NextProbe;

import javax.baja.nre.annotations.Facet;
import javax.baja.nre.annotations.NiagaraProperty;
import javax.baja.nre.annotations.NiagaraType;
import javax.baja.sys.BComponent;
import javax.baja.sys.BFacets;
import javax.baja.sys.Flags;
import javax.baja.sys.Property;
import javax.baja.sys.Sys;
import javax.baja.sys.Type;
import javax.baja.units.BUnit;

/** Two simulated Celsius samples converted by Niagara at slot initialization. */
@NiagaraType
@NiagaraProperty(
  name = "fahrenheitAtZeroC",
  type = "double",
  defaultValue = "BUnit.getUnit(\"celsius\").convertTo(BUnit.getUnit(\"fahrenheit\"), 0d)",
  flags = Flags.READONLY | Flags.TRANSIENT | Flags.SUMMARY,
  facets = @Facet("BFacets.makeNumeric(BUnit.getUnit(\"fahrenheit\"), 1)")
)
@NiagaraProperty(
  name = "fahrenheitAtHundredC",
  type = "double",
  defaultValue = "BUnit.getUnit(\"celsius\").convertTo(BUnit.getUnit(\"fahrenheit\"), 100d)",
  flags = Flags.READONLY | Flags.TRANSIENT | Flags.SUMMARY,
  facets = @Facet("BFacets.makeNumeric(BUnit.getUnit(\"fahrenheit\"), 1)")
)
public class BNextProbe extends BComponent
{
//region /*+ ------------ BEGIN BAJA AUTO GENERATED CODE ------------ +*/
//@formatter:off
/*@ $com.angeles.NextProbe.BNextProbe(2497706564)1.0$ @*/
/* Generated Sat Dec 19 15:17:30 CST 2026 by Slot-o-Matic (c) Tridium, Inc. 2012-2026 */

  //region Property "fahrenheitAtZeroC"

  /**
   * Slot for the {@code fahrenheitAtZeroC} property.
   * @see #getFahrenheitAtZeroC
   * @see #setFahrenheitAtZeroC
   */
  public static final Property fahrenheitAtZeroC = newProperty(Flags.READONLY | Flags.TRANSIENT | Flags.SUMMARY, BUnit.getUnit("celsius").convertTo(BUnit.getUnit("fahrenheit"), 0d), BFacets.makeNumeric(BUnit.getUnit("fahrenheit"), 1));

  /**
   * Get the {@code fahrenheitAtZeroC} property.
   * @see #fahrenheitAtZeroC
   */
  public double getFahrenheitAtZeroC() { return getDouble(fahrenheitAtZeroC); }

  /**
   * Set the {@code fahrenheitAtZeroC} property.
   * @see #fahrenheitAtZeroC
   */
  public void setFahrenheitAtZeroC(double v) { setDouble(fahrenheitAtZeroC, v, null); }

  //endregion Property "fahrenheitAtZeroC"

  //region Property "fahrenheitAtHundredC"

  /**
   * Slot for the {@code fahrenheitAtHundredC} property.
   * @see #getFahrenheitAtHundredC
   * @see #setFahrenheitAtHundredC
   */
  public static final Property fahrenheitAtHundredC = newProperty(Flags.READONLY | Flags.TRANSIENT | Flags.SUMMARY, BUnit.getUnit("celsius").convertTo(BUnit.getUnit("fahrenheit"), 100d), BFacets.makeNumeric(BUnit.getUnit("fahrenheit"), 1));

  /**
   * Get the {@code fahrenheitAtHundredC} property.
   * @see #fahrenheitAtHundredC
   */
  public double getFahrenheitAtHundredC() { return getDouble(fahrenheitAtHundredC); }

  /**
   * Set the {@code fahrenheitAtHundredC} property.
   * @see #fahrenheitAtHundredC
   */
  public void setFahrenheitAtHundredC(double v) { setDouble(fahrenheitAtHundredC, v, null); }

  //endregion Property "fahrenheitAtHundredC"

  //region Type

  @Override
  public Type getType() { return TYPE; }
  public static final Type TYPE = Sys.loadType(BNextProbe.class);

  //endregion Type

//@formatter:on
//endregion /*+ ------------ END BAJA AUTO GENERATED CODE -------------- +*/
}
