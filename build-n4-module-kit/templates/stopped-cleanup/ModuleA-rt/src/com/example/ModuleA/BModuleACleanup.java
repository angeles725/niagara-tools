/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA;

import java.util.List;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.RejectedExecutionException;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicLong;
import java.util.logging.Logger;

import javax.baja.nre.annotations.NiagaraAction;
import javax.baja.nre.annotations.NiagaraType;
import javax.baja.sys.BComplex;
import javax.baja.sys.BComponent;
import javax.baja.sys.BComponentEvent;
import javax.baja.sys.BRelTime;
import javax.baja.sys.Clock;
import javax.baja.sys.Flags;
import javax.baja.sys.Subscriber;
import javax.baja.sys.Sys;
import javax.baja.util.ExecutorUtil;

import com.example.ModuleA.model.ShutdownWait;
import com.example.ModuleA.model.StopSequence;

/**
 * BModuleACleanup — a component that holds a timer, an executor and a subscription, and gives them back in
 * {@link #stopped()} in one order, with a bounded wait (README.md of this template).
 *
 * <p>The order is timers, then executors, then subscriptions:</p>
 * <ol>
 *   <li><b>Timers.</b> The tick is what submits work to the executor. Cancel the source before the sink, so no
 *   task is queued behind a shutdown that has already begun (the stock service does the same: it cancels its ticket,
 *   then stops its worker). A cancelled ticket cannot fire again.</li>
 *   <li><b>Executors, with a bound.</b> {@link ShutdownWait#within} waits up to {@link #GRACE_MILLIS}, interrupts what
 *   is left and waits again: at most {@code 2 * GRACE_MILLIS}. {@code stopped()} is a callback that "should be kept
 *   short", and the stock {@code ExecutorUtil.shutdown} can hold it for 20 seconds. A task still running after the
 *   bound is logged, never waited for.</li>
 *   <li><b>Subscriptions, last.</b> A task that is still draining reads the components the subscriber holds;
 *   unsubscribing last keeps them subscribed (a proxy point keeps being refreshed) until the last task is done.
 *   The engine has already deactivated this component's own {@code BLink}s before it calls {@code stopped()}, and
 *   {@code isRunning()} is already false, so no link feeds {@code stopped()} new work.</li>
 * </ol>
 *
 * <p>Every step runs even if an earlier one threw ({@link StopSequence}); {@code super.stopped()} is last.</p>
 *
 * <p>[ev: code EngineManager.java:115-123] [ev: code javax/baja/sys/Subscriber.java:402-405]
 * [ev: code javax/baja/util/ExecutorUtil.java:43-67] [ev: code BWeatherService.java]</p>
 */
@NiagaraType
@NiagaraAction(
  name = "tick",
  flags = Flags.HIDDEN
)
public final class BModuleACleanup
  extends BComponent
{
  /*
   * Pre-slotomatic state: the AUTO region is absent. The build runs :slotomatic before :jar.
   */

  /** One wait of the executor shutdown; the whole step takes at most twice this. */
  public static final long GRACE_MILLIS = 2000L;

  /** The thread's name, so a thread dump shows whose it is. */
  public static final String THREAD_NAME = "ModuleA-cleanup";

  /** The period of the tick, in seconds. */
  public static final int TICK_SECONDS = 30;

  public BModuleACleanup() {}

  ////////////////////////////////////////////////////////////////
  // Lifecycle
  ////////////////////////////////////////////////////////////////

  /**
   * Takes the executor, the subscriber and, on a late mount, the timer; {@code started()} stays short. The timer
   * is armed here and in {@link #atSteadyState()}: a component dropped on a running station never sees the second.
   */
  @Override
  public void started()
    throws Exception
  {
    super.started();
    synchronized (lock)
    {
      executor = ExecutorUtil.newSingleThreadBackgroundExecutor(THREAD_NAME, 30L, TimeUnit.SECONDS);
      subscriber = Subscriber.make(this::onEvent);
      BComplex parent = getParent();
      if (parent instanceof BComponent) subscriber.subscribe((BComponent)parent, 0, null);
    }
    if (Sys.atSteadyState()) armTimer();
  }

  @Override
  public void atSteadyState()
    throws Exception
  {
    super.atSteadyState();
    if (isRunning()) armTimer();
  }

  /**
   * The release, in order: timers, executors, subscriptions. A failed step is logged with the others' outcomes and
   * does not stop them. {@code super.stopped()} runs last.
   */
  @Override
  public void stopped()
    throws Exception
  {
    List<StopSequence.Outcome> outcomes = new StopSequence()
      .step("timers", () -> cancelTimers())
      .step("executors", () -> stopExecutors())
      .step("subscriptions", () -> releaseSubscriptions())
      .run();
    String summary = StopSequence.summary(outcomes);
    for (StopSequence.Outcome o : outcomes)
    {
      if (!o.ok())
      {
        LOG.warning("stopped(): " + summary);
        break;
      }
    }
    super.stopped();
  }

  ////////////////////////////////////////////////////////////////
  // The three steps
  ////////////////////////////////////////////////////////////////

  /** Null-safe, so a start that failed half-way is still released. Cancelling twice is harmless. */
  private void cancelTimers()
  {
    synchronized (lock)
    {
      if (ticket != null) ticket.cancel();
      ticket = null;
    }
  }

  /** Shuts the executor down within {@code 2 * GRACE_MILLIS}; a task that will not end is reported, not awaited. */
  private void stopExecutors()
  {
    ExecutorService closing;
    synchronized (lock)
    {
      closing = executor;
      executor = null;
    }
    if (closing != null && !ShutdownWait.within(closing, GRACE_MILLIS))
      throw new IllegalStateException("a task is still running " + (2 * GRACE_MILLIS) + " ms after the shutdown began");
  }

  private void releaseSubscriptions()
  {
    synchronized (lock)
    {
      if (subscriber != null) subscriber.unsubscribeAll();
      subscriber = null;
    }
  }

  ////////////////////////////////////////////////////////////////
  // The work
  ////////////////////////////////////////////////////////////////

  /** Arms the periodic tick once; an earlier ticket is cancelled first, so a second call never stacks timers. */
  private void armTimer()
  {
    synchronized (lock)
    {
      if (!isRunning()) return;
      if (ticket != null) ticket.cancel();
      ticket = Clock.schedulePeriodically(this, BRelTime.makeSeconds(TICK_SECONDS), tick, null);
    }
  }

  /** The timer callback runs on the engine thread: it only hands the slow part to the executor. */
  public void doTick()
  {
    ExecutorService accepting;
    synchronized (lock)
    {
      accepting = executor;
    }
    if (accepting == null || !isRunning()) return;
    try
    {
      accepting.execute(this::slowWork);
    }
    catch (RejectedExecutionException closing)
    {
      LOG.fine("tick refused: the executor is shutting down");
    }
  }

  /** The blocking part. It ends when its thread is interrupted, which is how the shutdown reaches it. */
  private void slowWork()
  {
    ticks.incrementAndGet();
  }

  private void onEvent(BComponentEvent event)
  {
    events.incrementAndGet();
  }

  /** The ticks that ran on the executor since this object was made. */
  public long ticks()
  {
    return ticks.get();
  }

  /** The events the subscriber saw since this object was made. */
  public long events()
  {
    return events.get();
  }

  private static final Logger LOG = Logger.getLogger("ModuleA.cleanup");

  /** Guards ticket, executor and subscriber. A private lock: never {@code synchronized (this)}. */
  private final Object lock = new Object();
  private final AtomicLong ticks = new AtomicLong();
  private final AtomicLong events = new AtomicLong();

  private Clock.Ticket ticket;
  private ExecutorService executor;
  private Subscriber subscriber;
}
