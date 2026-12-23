/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA;

import java.util.concurrent.atomic.AtomicLong;
import java.util.logging.Logger;

import javax.baja.nre.annotations.Facet;
import javax.baja.nre.annotations.NiagaraAction;
import javax.baja.nre.annotations.NiagaraProperty;
import javax.baja.nre.annotations.NiagaraType;
import javax.baja.sys.Action;
import javax.baja.sys.BFacets;
import javax.baja.sys.BInteger;
import javax.baja.sys.BString;
import javax.baja.sys.BValue;
import javax.baja.sys.Context;
import javax.baja.sys.Flags;
import javax.baja.sys.Sys;
import javax.baja.sys.Type;
import javax.baja.util.BWorker;
import javax.baja.util.IFuture;
import javax.baja.util.Invocation;
import javax.baja.util.Worker;

import com.example.ModuleA.model.BoundedWorkQueue;

/**
 * BModuleAWorker — runs slow or blocking work on a thread of its own, behind a bounded queue, instead of on the
 * shared engine thread (types/background-worker.md).
 *
 * <p>{@code BWorker} has no {@code post} or {@code postAsync} method: it wraps a {@link Worker}, and the subclass
 * returns it from {@link #getWorker()} over its queue. The hand-off is the ASYNC action {@code submit}: its
 * {@code post()} override puts {@code new Invocation(this, action, arg, cx)} on the queue and returns at once. The
 * {@code Invocation} is the work item and it carries the submitter's Context; the worker thread runs it through
 * {@code doInvoke}, so {@link #doSubmit} gets that Context and the permission check and the action pipeline still
 * run.</p>
 *
 * <p>The queue holds {@code capacity} items. A full queue refuses the item, never blocks the caller and never grows:
 * {@code dropped} counts it. {@code queued} is the depth now and {@code processed} the items finished. The numbers
 * are published to the slots on every hand-off and every completion, from whichever thread it happens on.</p>
 *
 * <p>Stop: {@link #stopped()} stops the worker thread first ({@code BWorker.stopped()}, which interrupts it) and then
 * closes the queue, so the items still queued are discarded and counted as dropped, not left in the heap. Interrupting
 * a thread needs MANAGE_EXECUTION (module-permissions.xml).</p>
 *
 * <p>For a pool, extend {@code BThreadPoolWorker} instead, return a {@code ThreadPoolWorker} from
 * {@link #getWorker()}, and make the work thread-safe: {@code BThreadPoolWorker} has a {@code maxThreads} slot
 * (default 4) and runs the items on up to that many threads, in no fixed order.</p>
 *
 * <p>[ev: code javax/baja/util/BWorker.java:20-50] [ev: code javax/baja/util/Worker.java:41-66]
 * [ev: code javax/baja/util/Invocation.java:15-26] [ev: code ComponentSlotMap.java:1328-1354]
 * [ev: code BLoggingService.java:122]</p>
 */
@NiagaraType
@NiagaraProperty(
  name = "capacity",
  type = "int",
  defaultValue = "64",
  flags = Flags.SUMMARY,
  facets = @Facet("BFacets.make(BFacets.MIN, BInteger.make(1))")
)
@NiagaraProperty(
  name = "queued",
  type = "int",
  defaultValue = "0",
  flags = Flags.TRANSIENT | Flags.READONLY | Flags.SUMMARY
)
@NiagaraProperty(
  name = "dropped",
  type = "long",
  defaultValue = "0L",
  flags = Flags.TRANSIENT | Flags.READONLY | Flags.SUMMARY
)
@NiagaraProperty(
  name = "processed",
  type = "long",
  defaultValue = "0L",
  flags = Flags.TRANSIENT | Flags.READONLY
)
@NiagaraProperty(
  name = "lastResult",
  type = "String",
  defaultValue = "",
  flags = Flags.TRANSIENT | Flags.READONLY
)
@NiagaraAction(
  name = "submit",
  parameterType = "BString",
  defaultValue = "BString.make(\"\")",
  flags = Flags.ASYNC | Flags.OPERATOR
)
public final class BModuleAWorker
  extends BWorker
{
  /*
   * Pre-slotomatic state: the AUTO region is absent. The build runs :slotomatic before :jar.
   */

  public BModuleAWorker() {}

  ////////////////////////////////////////////////////////////////
  // Lifecycle
  ////////////////////////////////////////////////////////////////

  /**
   * Builds the queue and the worker, then lets {@code BWorker.started()} start the thread. The worker must exist
   * before {@code super.started()}: that call reads {@link #getWorker()}. Only allocation happens here; started()
   * stays short. {@code capacity} is read now, so a change takes effect at the next start.
   */
  @Override
  public void started()
    throws Exception
  {
    queue = new BoundedWorkQueue<Runnable>(Math.max(1, getCapacity()));
    worker = new Worker(new QueueTodo(queue));
    finished.set(0L);
    super.started();
    publish();
  }

  /**
   * Clean stop: the worker thread is told to stop (interrupted), then the queue is closed and what is still in it
   * is discarded and counted. Nothing is left running and nothing stays queued.
   */
  @Override
  public void stopped()
    throws Exception
  {
    super.stopped();
    BoundedWorkQueue<Runnable> closing = queue;
    if (closing != null)
    {
      int discarded = closing.close();
      if (discarded > 0) LOG.warning("stopped with " + discarded + " queued item(s): discarded and counted as dropped");
      publish();
    }
  }

  /** The Worker {@code BWorker} starts and stops; null until {@link #started()} has made it. */
  @Override
  public Worker getWorker()
  {
    return worker;
  }

  ////////////////////////////////////////////////////////////////
  // Hand-off and work
  ////////////////////////////////////////////////////////////////

  /**
   * The engine-side hand-off: queues the invocation (it carries the Context) and returns at once; always null, as
   * {@code BComponent.post} documents. Not running, or a full or closed queue: the item is refused, never queued.
   */
  @Override
  public IFuture post(Action action, BValue arg, Context cx)
  {
    if (action != submit) return super.post(action, arg, cx);
    BoundedWorkQueue<Runnable> accepting = queue;
    if (!isRunning() || accepting == null) return null;
    if (!accepting.offer(new Invocation(this, action, arg, cx)))
    {
      long dropped = accepting.dropped();
      if (BoundedWorkQueue.logDrop(dropped))
        LOG.warning("submit refused: queue full or closed; dropped so far " + dropped);
    }
    publish();
    return null;
  }

  /**
   * The slow work. Runs on the worker thread, entered through {@code doInvoke} with the Context the submitter
   * passed: pass it to every write on another component and to every invoke so each has a user and an audit record
   * (types/security.md § 2.4). Replace the body with the module's blocking I/O; keep each item short enough that a
   * stop interrupts it, and handle an InterruptedException by returning.
   *
   * <p>{@code lastResult} is the exception: it is this component's own read-only status, not a slot an operator may
   * write. A {@code set} with the submitter's Context asks {@code BUser.checkWrite}, which needs adminWrite on a slot
   * with no OPERATOR flag, so an operator allowed to {@code submit} would be refused after the work was done. It is
   * written with no Context. The audit keeps who submitted what: the framework writes the "Invoked submit" record,
   * with the user and the argument, once this method returns.
   * [ev: code ComplexSlotMap.java:662-672; BUser.java:902-911; ComponentSlotMap.java:1364-1367]</p>
   */
  public void doSubmit(BString payload, Context cx)
  {
    try
    {
      String text = payload == null ? "" : payload.getString();
      // null-context-ok: own read-only status; the submitter may hold no write permission on it
      set(lastResult, BString.make(text + " @ " + Thread.currentThread().getName()));
    }
    finally
    {
      finished.incrementAndGet();
      publish();
    }
  }

  /**
   * Writes the queue's own counters to the slots. The read and the writes sit under one lock so the last writer
   * always holds the newest numbers; no callback of this class takes that lock.
   */
  private void publish()
  {
    BoundedWorkQueue<Runnable> reading = queue;
    if (reading == null) return;
    synchronized (publishLock)
    {
      setQueued(reading.size());
      setDropped(reading.dropped());
      setProcessed(finished.get());
    }
  }

  ////////////////////////////////////////////////////////////////
  // The Worker's source of work
  ////////////////////////////////////////////////////////////////

  /** The thin Baja side of the queue: what {@code Worker} calls for its next item. */
  private static final class QueueTodo
    implements Worker.ITodo
  {
    QueueTodo(BoundedWorkQueue<Runnable> queue)
    {
      this.queue = queue;
    }

    /** Waits for the next item; {@code timeout} is the Worker's (0, the default, waits until one arrives). */
    @Override
    public Runnable todo(int timeout)
      throws InterruptedException
    {
      return queue.poll(timeout);
    }

    private final BoundedWorkQueue<Runnable> queue;
  }

  ////////////////////////////////////////////////////////////////
  // Fields
  ////////////////////////////////////////////////////////////////

  private static final Logger LOG = Logger.getLogger("ModuleA.worker");

  private final Object publishLock = new Object();
  private final AtomicLong finished = new AtomicLong();

  /** Non-null from started() on; closed (never replaced) by stopped(). */
  private volatile BoundedWorkQueue<Runnable> queue;
  private volatile Worker worker;
}
