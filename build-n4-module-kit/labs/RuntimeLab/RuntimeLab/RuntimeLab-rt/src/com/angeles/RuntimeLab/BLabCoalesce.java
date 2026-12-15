/*
 * Copyright 2026 Angeles. All Rights Reserved.
 */
package com.angeles.RuntimeLab;

import javax.baja.nre.annotations.NiagaraAction;
import javax.baja.nre.annotations.NiagaraProperty;
import javax.baja.nre.annotations.NiagaraType;
import javax.baja.sys.Action;
import javax.baja.sys.BComponent;
import javax.baja.sys.BInteger;
import javax.baja.sys.Context;
import javax.baja.sys.Flags;
import javax.baja.sys.Property;
import javax.baja.sys.Sys;
import javax.baja.sys.Type;

import com.angeles.RuntimeLab.model.ValueLog;

/**
 * BLabCoalesce — lab experiment LAB-2026-12-14-3: which queued ASYNC post wins. Writing {@code request} (0 or more)
 * posts {@code setpoint} with that value through the DEFAULT {@code post()} (no override: this is the engine queue
 * the experiment measures; {@code lint-async-arg-queue} warning here is expected). {@code doSetpoint} appends each
 * value it receives to {@code received} ({@link ValueLog}); a negative request clears the log. The value that
 * survives two posts before the engine runs is the answer.
 */
@NiagaraType
@NiagaraProperty(name = "request", type = "int", defaultValue = "-1", flags = Flags.OPERATOR)
@NiagaraProperty(
  name = "received",
  type = "String",
  defaultValue = "",
  flags = Flags.TRANSIENT | Flags.READONLY | Flags.SUMMARY
)
@NiagaraAction(
  name = "setpoint",
  parameterType = "BInteger",
  defaultValue = "BInteger.make(0)",
  flags = Flags.ASYNC | Flags.HIDDEN
)
public class BLabCoalesce
  extends BComponent
{
  /*
   * Pre-slotomatic state: the AUTO region is absent. The build runs :slotomatic before :jar.
   */

  /** The most values the log keeps. */
  public static final int MAX_VALUES = 16;

  public BLabCoalesce() {}

  /** Writing {@code request} posts the action (a negative value clears the log instead). */
  @Override
  public void changed(Property p, Context cx)
  {
    super.changed(p, cx);
    if (p != request || !isRunning()) return;
    if (getRequest() < 0)
    {
      setReceived("");
      return;
    }
    post(setpoint, BInteger.make(getRequest()), Context.NULL);
  }

  /** The ASYNC action: runs on the engine thread and logs what it received. */
  public void doSetpoint(BInteger value)
  {
    setReceived(ValueLog.append(getReceived(), value.getInt(), MAX_VALUES));
  }
}
