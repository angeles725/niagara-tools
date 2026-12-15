/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.kitCommon.model;

import java.util.concurrent.ArrayBlockingQueue;
import java.util.concurrent.RejectedExecutionException;
import java.util.concurrent.ThreadFactory;
import java.util.concurrent.ThreadPoolExecutor;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicInteger;

/**
 * BoundedExecutor — a module-owned single-thread executor with a bounded queue and a lifecycle. The thread is
 * named {@code <prefix>N} so a thread dump identifies the module; a full queue or a stopped executor refuses the
 * task ({@link #execute} returns false) instead of growing in the heap or throwing into the caller. A component
 * starts it in {@code started()} and calls {@link #stop} in {@code stopped()} (shutdownNow needs the
 * MANAGE_EXECUTION permission in the module's module-permissions.xml). Pure Java.
 */
public final class BoundedExecutor
{
  private final ThreadPoolExecutor pool;
  private final int capacity;

  private BoundedExecutor(String prefix, int capacity)
  {
    this.capacity = capacity;
    final AtomicInteger counter = new AtomicInteger();
    ThreadFactory names = new ThreadFactory()
    {
      @Override
      public Thread newThread(Runnable r)
      {
        Thread thread = new Thread(r, prefix + counter.incrementAndGet());
        thread.setDaemon(true);
        return thread;
      }
    };
    this.pool = new ThreadPoolExecutor(1, 1, 0L, TimeUnit.MILLISECONDS, new ArrayBlockingQueue<Runnable>(capacity),
      names, new ThreadPoolExecutor.AbortPolicy());
  }

  /** A running executor whose queue holds at most {@code queueCapacity} waiting tasks (at least one). */
  public static BoundedExecutor start(String threadPrefix, int queueCapacity)
  {
    return new BoundedExecutor(threadPrefix, Math.max(1, queueCapacity));
  }

  /** True while tasks are accepted: after {@link #start} and before {@link #stop}. */
  public boolean isRunning()
  {
    return !pool.isShutdown();
  }

  /** How many tasks may wait for the thread. */
  public int capacity()
  {
    return capacity;
  }

  /** Hands the task to the thread; false when the queue is full or the executor is stopped (the task never runs). */
  public boolean execute(Runnable task)
  {
    try
    {
      pool.execute(task);
      return true;
    }
    catch (RejectedExecutionException e)
    {
      return false;
    }
  }

  /** Stops the thread and drops the waiting tasks; calling it again does nothing. */
  public void stop()
  {
    pool.shutdownNow();
  }
}
