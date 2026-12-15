/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.concurrent.ArrayBlockingQueue;
import java.util.concurrent.ThreadFactory;
import java.util.concurrent.ThreadPoolExecutor;
import java.util.concurrent.TimeUnit;

/**
 * BoundedExecutor — the executor behind a stream of blocking items, zero-Baja so a plain JUnit test runs it
 * without a station (README.md of this template).
 *
 * <p>{@code ExecutorUtil.newSingleThreadBackgroundExecutor} gives one named thread that exits when idle, but its
 * queue is an unbounded {@code LinkedBlockingQueue}: a producer that outruns a blocked task grows the heap without
 * limit. This builds the same executor with a bounded queue: {@code corePoolSize} 0 to 1 thread in effect, the idle
 * thread timed out after {@code keepAliveMillis}, a task that does not fit refused with
 * {@code RejectedExecutionException} (the {@code AbortPolicy}), never blocking the caller. The caller counts the
 * refusal. The {@link ThreadFactory} names the thread: the adapter passes
 * {@code ConcurrencyUtil.defaultThreadFactory(prefix)}, so this class has no Baja import.</p>
 */
public final class BoundedExecutor
{
  private BoundedExecutor() {}

  /**
   * One thread, at most {@code capacity} tasks waiting, a thread that exits after {@code keepAliveMillis} with
   * nothing to do and is made again by the next task. Shut it down with {@code ExecutorUtil.shutdown(executor)}.
   */
  public static ThreadPoolExecutor singleThread(int capacity, long keepAliveMillis, ThreadFactory factory)
  {
    if (capacity < 1) throw new IllegalArgumentException("capacity must be at least 1: " + capacity);
    if (keepAliveMillis < 1)
      throw new IllegalArgumentException("keepAliveMillis must be at least 1: " + keepAliveMillis);
    if (factory == null) throw new NullPointerException("factory");
    ThreadPoolExecutor executor = new ThreadPoolExecutor(1, 1, keepAliveMillis, TimeUnit.MILLISECONDS,
      new ArrayBlockingQueue<Runnable>(capacity), factory, new ThreadPoolExecutor.AbortPolicy());
    executor.allowCoreThreadTimeOut(true);
    return executor;
  }
}
