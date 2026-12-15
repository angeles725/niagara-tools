/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA;

import java.util.concurrent.ExecutorService;
import java.util.concurrent.RejectedExecutionException;
import java.util.concurrent.atomic.AtomicLong;
import java.util.logging.Logger;

import javax.baja.nre.annotations.NiagaraType;
import javax.baja.sys.BComponent;
import javax.baja.util.ConcurrencyUtil;
import javax.baja.util.ExecutorUtil;

import com.example.ModuleA.model.BoundedExecutor;

/**
 * BModuleAExporter — runs blocking items on a named, bounded executor that {@code started()} creates and
 * {@code stopped()} shuts down (README.md of this template).
 *
 * <p>The three calls it uses are the ones Niagara ships in {@code javax.baja.util}:</p>
 * <ul>
 *   <li>{@code ConcurrencyUtil.defaultThreadFactory(prefix)}: the JDK default factory with the prefix put in
 *   front of each thread's name, so a thread dump shows whose thread it is.</li>
 *   <li>{@code ExecutorUtil.newSingleThreadBackgroundExecutor(name, keepAlive, unit)}: one thread that exits when
 *   idle. Its queue is unbounded, so this class builds the same shape with a bound ({@link BoundedExecutor}) and
 *   keeps the Niagara factory for the name. Use the {@code ExecutorUtil} call itself when the producer is bounded
 *   by construction (one operator action at a time).</li>
 *   <li>{@code ExecutorUtil.shutdown(service)}: {@code shutdown()}, a wait of up to 10 seconds, then
 *   {@code shutdownNow()} and a second wait of up to 10 seconds. It is the stock cleanup, and its worst case is 20
 *   seconds inside {@code stopped()}: a task must end when it is interrupted, or use the bounded wait of
 *   {@code templates/stopped-cleanup}.</li>
 * </ul>
 *
 * <p>{@code shutdown()} and {@code shutdownNow()} modify threads, so the module requests MANAGE_EXECUTION
 * (module-permissions.xml); without it {@code stopped()} is denied and the thread outlives the component.</p>
 *
 * <p>[ev: code javax/baja/util/ExecutorUtil.java:43-67] [ev: code javax/baja/util/ExecutorUtil.java:89-100]
 * [ev: code javax/baja/util/ConcurrencyUtil.java:28-47]</p>
 */
@NiagaraType
public final class BModuleAExporter
  extends BComponent
{
  /*
   * Pre-slotomatic state: the AUTO region is absent. The build runs :slotomatic before :jar.
   */

  /** Thread-name prefix: the module and the purpose. Every thread this class starts begins with it. */
  public static final String THREAD_PREFIX = "ModuleA-export";

  /** Tasks that may wait behind the one that runs. Size it to a burst, not to the day. */
  public static final int CAPACITY = 64;

  /** An idle thread exits after this long and is made again by the next task. */
  public static final long KEEP_ALIVE_MILLIS = 30000L;

  public BModuleAExporter() {}

  /** Creates the executor. Only allocation happens here; {@code started()} stays short. */
  @Override
  public void started()
    throws Exception
  {
    super.started();
    refused.set(0L);
    executor = BoundedExecutor.singleThread(CAPACITY, KEEP_ALIVE_MILLIS,
      ConcurrencyUtil.defaultThreadFactory(THREAD_PREFIX));
  }

  /**
   * Shuts the executor down before {@code super.stopped()}. The field is cleared first, so a {@link #submit} that
   * arrives during the wait is refused instead of queued behind a dying executor.
   */
  @Override
  public void stopped()
    throws Exception
  {
    ExecutorService closing = executor;
    executor = null;
    if (closing != null) ExecutorUtil.shutdown(closing);
    super.stopped();
  }

  /**
   * Queues one blocking item. False when the component is not running or the queue is full; the caller never
   * waits. Write results back with {@code set(slot, value, cx)} from inside the task, with the Context the
   * submitter passed, and make the task end when its thread is interrupted.
   */
  public boolean submit(Runnable work)
  {
    ExecutorService accepting = executor;
    if (accepting == null || !isRunning()) return false;
    try
    {
      accepting.execute(work);
      return true;
    }
    catch (RejectedExecutionException full)
    {
      long n = refused.incrementAndGet();
      if (n == 1L || n % 100L == 0L) LOG.warning("submit refused: queue full or shutting down; refused so far " + n);
      return false;
    }
  }

  /** The items refused since the last start. */
  public long refused()
  {
    return refused.get();
  }

  private static final Logger LOG = Logger.getLogger("ModuleA.exporter");

  private final AtomicLong refused = new AtomicLong();

  /** Non-null from started() until stopped() begins. */
  private volatile ExecutorService executor;
}
