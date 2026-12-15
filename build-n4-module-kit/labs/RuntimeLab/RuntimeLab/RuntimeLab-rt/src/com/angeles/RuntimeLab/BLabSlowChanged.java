/*
 * Copyright 2026 Angeles. All Rights Reserved.
 */
package com.angeles.RuntimeLab;

import javax.baja.nre.annotations.NiagaraProperty;
import javax.baja.nre.annotations.NiagaraType;
import javax.baja.sys.BComponent;
import javax.baja.sys.Context;
import javax.baja.sys.Flags;
import javax.baja.sys.Property;
import javax.baja.sys.Sys;
import javax.baja.sys.Type;

import com.angeles.RuntimeLab.model.Delay;
import com.angeles.RuntimeLab.model.ThreadLog;

/**
 * BLabSlowChanged — lab experiment LAB-2026-12-14-2: what a slow {@code changed()} does to the writer. Writing
 * {@code trigger} records the thread in {@code threads} and then sleeps {@code sleepMs} inside {@code changed()}.
 * {@code sleepMs} is 0 by default and cut to {@link Delay#MAX_MS}, so an idle component never blocks a thread.
 */
@NiagaraType
@NiagaraProperty(name = "trigger", type = "String", defaultValue = "", flags = Flags.OPERATOR)
@NiagaraProperty(name = "sleepMs", type = "int", defaultValue = "0", flags = Flags.OPERATOR | Flags.SUMMARY)
@NiagaraProperty(
  name = "threads",
  type = "String",
  defaultValue = "",
  flags = Flags.TRANSIENT | Flags.READONLY | Flags.SUMMARY
)
public class BLabSlowChanged
  extends BComponent
{
  /*
   * Pre-slotomatic state: the AUTO region is absent. The build runs :slotomatic before :jar.
   */

  public BLabSlowChanged() {}

  /** Writing {@code trigger} records the thread, then waits {@code sleepMs} on that same thread. */
  @Override
  public void changed(Property p, Context cx)
  {
    super.changed(p, cx);
    if (p != trigger || !isRunning()) return;
    setThreads(ThreadLog.record(getThreads(), "changed", Thread.currentThread().getName(), 8));
    Delay.await(getSleepMs());
  }
}
