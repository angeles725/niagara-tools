/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA;

import javax.baja.nre.annotations.NiagaraProperty;
import javax.baja.nre.annotations.NiagaraType;
import javax.baja.sys.BComponent;
import javax.baja.sys.Flags;
import javax.baja.sys.Property;
import javax.baja.sys.Sys;
import javax.baja.sys.Type;

/**
 * BModuleABand — the component a user drops from the palette: one {@link BModuleARange} slot, which Workbench
 * shows through the module's field editor instead of the default expandable struct.
 *
 * <p>The component is only there to hold the value. A module whose standard slots the default property sheet already
 * renders well (rung 0 of the ladder, types/wb-widgets.md) needs no -wb part at all: delete the -wb part, its map
 * row and its plumbing, rather than keep an editor nobody needs.</p>
 */
@NiagaraType
@NiagaraProperty(name = "range", type = "BModuleARange", defaultValue = "new BModuleARange()", flags = Flags.SUMMARY)
public class BModuleABand
  extends BComponent
{
  /*
   * Pre-slotomatic state: the AUTO region is absent. The build runs :slotomatic before :jar.
   */

  /** Type loading needs the public no-arg constructor. */
  public BModuleABand() {}
}
