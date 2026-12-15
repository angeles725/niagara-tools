/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA;

import javax.baja.nre.annotations.NiagaraProperty;
import javax.baja.nre.annotations.NiagaraType;
import javax.baja.sys.BStruct;
import javax.baja.sys.Property;
import javax.baja.sys.Sys;
import javax.baja.sys.Type;

/**
 * BModuleARange — a low and a high value kept together as one struct: the value type the field editor
 * {@code BModuleARangeFE} (the -wb part) edits as a unit, because the two slots are only meaningful as a pair
 * (types/wb-widgets.md § How much wb is enough, rung 1; types/logic-authoring.md § BStruct boilerplate).
 *
 * <p>A struct has frozen slots only: no actions, no topics, no dynamic slots. The rule that decides a legal range
 * is {@link com.example.ModuleA.model.RangeRule}, which has no Baja import, so the editor and a test share it.</p>
 */
@NiagaraType
@NiagaraProperty(name = "low", type = "double", defaultValue = "0d")
@NiagaraProperty(name = "high", type = "double", defaultValue = "100d")
public class BModuleARange
  extends BStruct
{
  /*
   * Pre-slotomatic state: the AUTO region is absent. The build runs :slotomatic before :jar.
   */

  /** Type loading needs the public no-arg constructor. */
  public BModuleARange() {}
}
