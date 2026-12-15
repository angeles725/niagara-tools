/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA;

import java.util.logging.Logger;

import javax.baja.util.CoalesceQueue;
import javax.baja.util.Queue;
import javax.baja.util.QueueFullException;

import com.example.ModuleA.model.BoundedOffer;
import com.example.ModuleA.model.FullPolicy;

/**
 * IngestQueue — a sized {@code javax.baja.util.Queue} with a stated full-queue policy (README.md of this
 * template). Hand {@link #queue()} to a {@code Worker}: {@code new Worker(ingest.queue())}, because {@code Queue}
 * is a {@code Worker.ITodo}; the producer calls {@link #offer} and never blocks.
 *
 * <p>Both constructors of {@code Queue} and {@code CoalesceQueue} without a size hold
 * {@code Integer.MAX_VALUE} items. A queue behind a blocked worker then grows in the heap without limit; this class
 * has no way to be built without a size. {@code CoalesceQueue(n)} is the bounded form when a newer item should
 * replace an equal queued one ({@code ICoalesceable}): it merges a duplicate first and throws
 * {@code QueueFullException} only when it has to add a new entry.</p>
 *
 * <p>[ev: code javax/baja/util/Queue.java:22-38] [ev: code javax/baja/util/Queue.java:188-203]
 * [ev: corpus B667 §667.2]</p>
 */
public final class IngestQueue
{
  /** A plain FIFO of at most {@code capacity} items; a capacity below 1 is a programming error. */
  public static IngestQueue sized(int capacity, FullPolicy policy)
  {
    return new IngestQueue(new Queue(checked(capacity)), policy);
  }

  /** A FIFO that merges an equal queued item into the newer one, of at most {@code capacity} entries. */
  public static IngestQueue coalescing(int capacity, FullPolicy policy)
  {
    return new IngestQueue(new CoalesceQueue(checked(capacity)), policy);
  }

  private IngestQueue(Queue queue, FullPolicy policy)
  {
    this.queue = queue;
    this.offers = new BoundedOffer<Object>(policy);
  }

  /**
   * Offers one item under the policy; never blocks. The caller turns {@code REFUSED} into its own answer (a fault
   * on the action, an error to the user). A loss is logged for the first and then every 100th.
   */
  public BoundedOffer.Result offer(Object item)
  {
    BoundedOffer.Result result = offers.offer(store, item);
    if (result == BoundedOffer.Result.DROPPED_NEW || result == BoundedOffer.Result.ADDED_DROPPING_OLDEST)
    {
      long lost = offers.dropped();
      if (BoundedOffer.logThis(lost))
        LOG.warning("queue full: lost " + lost + " item(s) so far, size " + queue.maxSize());
    }
    return result;
  }

  /** The queue itself, for {@code new Worker(queue)}. */
  public Queue queue()
  {
    return queue;
  }

  public long dropped()
  {
    return offers.dropped();
  }

  public long refused()
  {
    return offers.refused();
  }

  private static int checked(int capacity)
  {
    if (capacity < 1) throw new IllegalArgumentException("capacity must be at least 1: " + capacity);
    return capacity;
  }

  /** The Baja side of {@link BoundedOffer.Store}: {@code enqueue} throws when full, {@code dequeue()} never waits. */
  private final BoundedOffer.Store<Object> store = new BoundedOffer.Store<Object>()
  {
    @Override
    public boolean tryAdd(Object item)
    {
      try
      {
        return queue.enqueue(item);
      }
      catch (QueueFullException full)
      {
        return false;
      }
    }

    @Override
    public boolean dropOldest()
    {
      return queue.dequeue() != null;
    }
  };

  private static final Logger LOG = Logger.getLogger("ModuleA.ingest");

  private final Queue queue;
  private final BoundedOffer<Object> offers;
}
