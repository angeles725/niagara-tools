/*
 * Copyright 2026 Angeles. All Rights Reserved.
 */
package com.angeles.RuntimeLab;

import javax.baja.nre.annotations.NiagaraAction;
import javax.baja.nre.annotations.NiagaraProperty;
import javax.baja.nre.annotations.NiagaraType;
import javax.baja.sys.Action;
import javax.baja.sys.BComponent;
import javax.baja.sys.Context;
import javax.baja.sys.Flags;
import javax.baja.sys.Property;
import javax.baja.sys.Sys;
import javax.baja.sys.Type;

import com.angeles.RuntimeLab.model.Delay;

/**
 * BLabMonitorHold — lab experiment LAB-2026-12-14-5 (monitor deadlock) and the engine blocker of LAB-2026-12-14-3.
 * Writing {@code trigger} posts the ASYNC {@code hold} action, which takes this component's own monitor
 * ({@code synchronized (this)}) and sleeps {@code holdMs} on the engine thread. A slot write from another thread
 * while it holds shows whether either side hangs. {@code holdMs} is 0 by default (the action then does nothing) and
 * cut to {@link Delay#MAX_MS}; {@code state} says idle, holding or done.
 */
@NiagaraType
@NiagaraProperty(name = "trigger", type = "String", defaultValue = "", flags = Flags.OPERATOR)
@NiagaraProperty(name = "holdMs", type = "int", defaultValue = "0", flags = Flags.OPERATOR | Flags.SUMMARY)
@NiagaraProperty(name = "probe", type = "int", defaultValue = "0", flags = Flags.OPERATOR)
@NiagaraProperty(
  name = "state",
  type = "String",
  defaultValue = "idle",
  flags = Flags.TRANSIENT | Flags.READONLY | Flags.SUMMARY
)
@NiagaraAction(name = "hold", flags = Flags.ASYNC | Flags.HIDDEN)
public class BLabMonitorHold
  extends BComponent
{
  /*
   * Pre-slotomatic state: the AUTO region is absent. The build runs :slotomatic before :jar.
   */

  public BLabMonitorHold() {}

  /** Writing {@code trigger} posts {@code hold} (default {@code post()}: the engine thread). */
  @Override
  public void changed(Property p, Context cx)
  {
    super.changed(p, cx);
    if (p == trigger && isRunning()) post(hold, null, Context.NULL);
  }

  /** The ASYNC action: holds this component's monitor for {@code holdMs}. */
  public void doHold()
  {
    int ms = Delay.clamp(getHoldMs());
    if (ms == 0) return;
    synchronized (this)
    {
      setState("holding");
      Delay.await(ms);
      setState("done");
    }
  }
}
