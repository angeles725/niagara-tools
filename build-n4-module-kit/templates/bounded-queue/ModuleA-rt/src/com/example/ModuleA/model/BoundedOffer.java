/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.concurrent.atomic.AtomicLong;

/**
 * BoundedOffer — what happens when an item is offered to a bounded queue that may be full, zero-Baja so a plain
 * JUnit test runs it without a station (README.md of this template).
 *
 * <p>A bounded {@code javax.baja.util.Queue} answers a full queue with {@code QueueFullException}. That is a
 * signal, not a policy: the module still has to say whether the new item, the oldest item or the caller pays.
 * {@link FullPolicy} names the three answers and this class applies one of them against a {@link Store}, so the
 * rule is one tested piece of code instead of a {@code catch} block copied beside every {@code enqueue}.</p>
 *
 * <p>Counting: {@link #dropped} counts every item that was lost, the evicted old one and the discarded new one
 * alike; {@link #refused} counts the items handed back to the caller under {@link FullPolicy#REFUSE}. Thread-safe
 * counters; the store does its own locking (a {@code Queue} is synchronized).</p>
 */
public final class BoundedOffer<T>
{
  /** The queue as this class needs it: add if there is room, and drop the oldest. Neither blocks. */
  public interface Store<T>
  {
    /** Adds the item and returns true, or returns false when the store is full. */
    boolean tryAdd(T item);

    /** Removes the oldest item and returns true, or returns false when the store holds none. */
    boolean dropOldest();
  }

  /** What became of one offered item. */
  public enum Result
  {
    /** It fit. Nothing was lost. */
    ADDED,

    /** The store was full: the oldest item was dropped and this one was added. */
    ADDED_DROPPING_OLDEST,

    /** It was not stored and is lost (counted in {@link #dropped}). */
    DROPPED_NEW,

    /** It was not stored and the caller must say so (counted in {@link #refused}). */
    REFUSED
  }

  public BoundedOffer(FullPolicy policy)
  {
    if (policy == null) throw new NullPointerException("policy");
    this.policy = policy;
  }

  /** Offers one item. A null item is a NullPointerException and is not counted. */
  public Result offer(Store<T> store, T item)
  {
    if (item == null) throw new NullPointerException("item");
    if (store.tryAdd(item)) return Result.ADDED;
    switch (policy)
    {
      case REFUSE:
        refused.incrementAndGet();
        return Result.REFUSED;
      case DROP_OLDEST:
        boolean evicted = store.dropOldest();
        if (evicted) dropped.incrementAndGet();
        if (store.tryAdd(item)) return evicted ? Result.ADDED_DROPPING_OLDEST : Result.ADDED;
        // another producer took the room between the drop and the add: the new item is lost as well
        dropped.incrementAndGet();
        return Result.DROPPED_NEW;
      default:
        dropped.incrementAndGet();
        return Result.DROPPED_NEW;
    }
  }

  /** The items lost since this object was made. */
  public long dropped()
  {
    return dropped.get();
  }

  /** The items handed back under {@link FullPolicy#REFUSE}. */
  public long refused()
  {
    return refused.get();
  }

  /** True when the drop that made {@code total} the count gets a log line: the first, then every 100th. */
  public static boolean logThis(long total)
  {
    return total == 1L || (total > 0L && total % 100L == 0L);
  }

  private final FullPolicy policy;
  private final AtomicLong dropped = new AtomicLong();
  private final AtomicLong refused = new AtomicLong();
}
