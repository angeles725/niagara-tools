/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.ArrayDeque;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.locks.Condition;
import java.util.concurrent.locks.ReentrantLock;

/**
 * BoundedWorkQueue — the queue behind a worker, with its bound and its counters, zero-Baja so a plain JUnit test
 * runs it without a station (types/background-worker.md § 2).
 *
 * <p>The bound is the point: {@code javax.baja.util.Queue}'s no-argument constructor holds
 * {@code Integer.MAX_VALUE} items, so a producer that outruns a blocked worker grows the heap without limit. This
 * queue refuses an item at {@code capacity} ({@link #offer} returns false and counts it in {@link #dropped}), the
 * way {@code Queue.enqueue} throws {@code QueueFullException} at its {@code maxSize}, and it never blocks the
 * producer. The Baja adapter ({@code BModuleAWorker}) wraps it in a {@code Worker.ITodo}.</p>
 *
 * <p>Thread-safe: any thread offers, the worker thread polls, {@link #close} comes from the stopping thread.</p>
 */
public final class BoundedWorkQueue<T>
{
  /** The adapter logs a refused item for the first drop and then for every this many. */
  public static final int LOG_EVERY = 100;

  /** A queue of at most {@code capacity} items; a capacity below 1 is a programming error. */
  public BoundedWorkQueue(int capacity)
  {
    if (capacity < 1) throw new IllegalArgumentException("capacity must be at least 1: " + capacity);
    this.capacity = capacity;
    this.items = new ArrayDeque<T>(Math.min(capacity, 1024));
  }

  /**
   * Adds an item at the tail without waiting. False when the queue is full or closed: the item is not kept and
   * {@link #dropped} counts it. A null item is a NullPointerException and is not counted.
   */
  public boolean offer(T item)
  {
    if (item == null) throw new NullPointerException("item");
    lock.lock();
    try
    {
      if (closed || items.size() >= capacity)
      {
        dropped++;
        return false;
      }
      items.addLast(item);
      notEmpty.signal();
      return true;
    }
    finally
    {
      lock.unlock();
    }
  }

  /**
   * Takes the head, waiting up to {@code timeoutMillis}; a timeout of 0 or less waits until an item arrives, the
   * queue is closed or the thread is interrupted (the convention of {@code Queue.dequeue(int)}). Null on timeout
   * and when the queue is closed and empty.
   */
  public T poll(long timeoutMillis)
    throws InterruptedException
  {
    long nanos = TimeUnit.MILLISECONDS.toNanos(timeoutMillis);
    lock.lockInterruptibly();
    try
    {
      while (items.isEmpty() && !closed)
      {
        if (timeoutMillis <= 0) notEmpty.await();
        else if (nanos <= 0) return null;
        else nanos = notEmpty.awaitNanos(nanos);
      }
      return items.pollFirst();
    }
    finally
    {
      lock.unlock();
    }
  }

  /**
   * Stops the queue: later offers are refused, a waiting {@link #poll} returns null, and the items still queued are
   * discarded and counted as dropped. Returns how many were discarded; a second call returns 0.
   */
  public int close()
  {
    lock.lock();
    try
    {
      if (closed) return 0;
      closed = true;
      int discarded = items.size();
      dropped += discarded;
      items.clear();
      notEmpty.signalAll();
      return discarded;
    }
    finally
    {
      lock.unlock();
    }
  }

  /** The items waiting now. */
  public int size()
  {
    lock.lock();
    try
    {
      return items.size();
    }
    finally
    {
      lock.unlock();
    }
  }

  /** The items refused (queue full or closed) or discarded at {@link #close}, since this queue was made. */
  public long dropped()
  {
    lock.lock();
    try
    {
      return dropped;
    }
    finally
    {
      lock.unlock();
    }
  }

  public int capacity()
  {
    return capacity;
  }

  public boolean isClosed()
  {
    lock.lock();
    try
    {
      return closed;
    }
    finally
    {
      lock.unlock();
    }
  }

  /** True when the drop that made {@code dropped} the total gets a log line: the first, then every LOG_EVERY-th. */
  public static boolean logDrop(long dropped)
  {
    return dropped == 1 || (dropped > 0 && dropped % LOG_EVERY == 0);
  }

  private final int capacity;
  private final ArrayDeque<T> items;
  private final ReentrantLock lock = new ReentrantLock();
  private final Condition notEmpty = lock.newCondition();
  private long dropped;
  private boolean closed;
}
