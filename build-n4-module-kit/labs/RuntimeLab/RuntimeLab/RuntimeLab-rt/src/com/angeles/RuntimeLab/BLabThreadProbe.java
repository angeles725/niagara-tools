/*
 * Copyright 2026 Angeles. All Rights Reserved.
 */
package com.angeles.RuntimeLab;

import javax.baja.nre.annotations.NiagaraAction;
import javax.baja.nre.annotations.NiagaraProperty;
import javax.baja.nre.annotations.NiagaraType;
import javax.baja.sys.Action;
import javax.baja.sys.BComponent;
import javax.baja.sys.BRelTime;
import javax.baja.sys.Clock;
import javax.baja.sys.Context;
import javax.baja.sys.Flags;
import javax.baja.sys.Property;
import javax.baja.sys.Sys;
import javax.baja.sys.Type;

import com.angeles.RuntimeLab.model.ThreadLog;

/**
 * BLabThreadProbe — lab experiment LAB-2026-12-14-2: which thread runs {@code changed()}, a plain action and a timer
 * callback. Each writes {@code site=thread} to the {@code threads} slot ({@link ThreadLog}).
 *
 * <p>Writing {@code trigger} records {@code changed=<thread>} and arms one {@code timerFired} ticket, which records
 * {@code timer=<thread>}; the {@code record} action records {@code action=<thread>} on the thread that invoked it
 * (Workbench or a browser). The value {@code reset} clears the log. Idle, the component does nothing.</p>
 */
@NiagaraType
@NiagaraProperty(name = "trigger", type = "String", defaultValue = "", flags = Flags.OPERATOR)
@NiagaraProperty(
  name = "threads",
  type = "String",
  defaultValue = "",
  flags = Flags.TRANSIENT | Flags.READONLY | Flags.SUMMARY
)
@NiagaraAction(name = "record", flags = Flags.OPERATOR)
@NiagaraAction(name = "timerFired", flags = Flags.HIDDEN)
public class BLabThreadProbe
  extends BComponent
{
  /*
   * Pre-slotomatic state: the AUTO region is absent. The build runs :slotomatic before :jar.
   */

  /** How long after a trigger the timer callback runs. */
  public static final long TIMER_DELAY_MS = 500L;

  /** The most entries the log keeps. */
  public static final int MAX_ENTRIES = 8;

  public BLabThreadProbe() {}

  @Override
  public void stopped() throws Exception
  {
    if (ticket != null) { ticket.cancel(); ticket = null; }
    super.stopped();
  }

  /** Records the thread that runs the write of {@code trigger}, then arms the timer. */
  @Override
  public void changed(Property p, Context cx)
  {
    super.changed(p, cx);
    if (p != trigger || !isRunning()) return;
    if ("reset".equals(getTrigger()))
    {
      setThreads("");
      return;
    }
    note("changed");
    if (ticket != null) ticket.cancel();
    ticket = Clock.schedule(this, BRelTime.make(TIMER_DELAY_MS), timerFired, null);
  }

  /** The plain action: runs on the thread of its caller. */
  public void doRecord()
  {
    note("action");
  }

  /** The timer callback. */
  public void doTimerFired()
  {
    note("timer");
  }

  private void note(String site)
  {
    setThreads(ThreadLog.record(getThreads(), site, Thread.currentThread().getName(), MAX_ENTRIES));
  }

  /** The armed one-shot ticket; null when none. */
  private Clock.Ticket ticket;
}
