/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicReference;

import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link BoundedWorkQueue}; run it with {@code toolbelt/run-pure-test.sh}. */
public class BoundedWorkQueueTest
{
  @Test
  public void offerStopsAtCapacityAndCountsTheDrop()
    throws Exception
  {
    BoundedWorkQueue<String> q = new BoundedWorkQueue<String>(2);
    assertTrue(q.offer("a"));
    assertTrue(q.offer("b"));
    assertFalse(q.offer("c"));
    assertFalse(q.offer("d"));
    assertEquals(2, q.size());
    assertEquals(2, q.capacity());
    assertEquals(2L, q.dropped());
    // a refused item is not queued: the two that fit come out, in order, and then nothing
    assertEquals("a", q.poll(1));
    assertEquals("b", q.poll(1));
    assertNull(q.poll(1));
  }

  @Test
  public void aSlotFreedByPollTakesTheNextOffer()
    throws Exception
  {
    BoundedWorkQueue<String> q = new BoundedWorkQueue<String>(1);
    assertTrue(q.offer("a"));
    assertFalse(q.offer("b"));
    assertEquals("a", q.poll(1));
    assertTrue(q.offer("c"));
    assertEquals(1L, q.dropped());
    assertEquals("c", q.poll(1));
  }

  @Test
  public void aCapacityBelowOneAndANullItemAreRefused()
  {
    try
    {
      new BoundedWorkQueue<String>(0);
      fail("capacity 0 accepted");
    }
    catch (IllegalArgumentException expected)
    {
      assertEquals("capacity must be at least 1: 0", expected.getMessage());
    }
    BoundedWorkQueue<String> q = new BoundedWorkQueue<String>(1);
    try
    {
      q.offer(null);
      fail("null accepted");
    }
    catch (NullPointerException expected)
    {
      assertEquals(0, q.size());
      assertEquals(0L, q.dropped());
    }
  }

  @Test
  public void pollTimesOutOnAnEmptyQueue()
    throws Exception
  {
    assertNull(new BoundedWorkQueue<String>(1).poll(5));
  }

  @Test
  public void closeDiscardsWhatIsQueuedAndRefusesTheRest()
    throws Exception
  {
    BoundedWorkQueue<String> q = new BoundedWorkQueue<String>(3);
    q.offer("a");
    q.offer("b");
    assertEquals(2, q.close());
    assertTrue(q.isClosed());
    assertEquals(0, q.size());
    assertEquals(2L, q.dropped());          // the two discarded items count as dropped
    assertFalse(q.offer("c"));
    assertEquals(3L, q.dropped());
    assertNull(q.poll(1));
    assertEquals(0, q.close());             // a second close discards nothing
    assertEquals(3L, q.dropped());
  }

  @Test
  public void aWaitingPollWakesWhenAnItemArrives()
    throws Exception
  {
    final BoundedWorkQueue<String> q = new BoundedWorkQueue<String>(1);
    final AtomicReference<String> got = new AtomicReference<String>();
    final CountDownLatch done = new CountDownLatch(1);
    Thread t = new Thread(new Runnable()
    {
      @Override
      public void run()
      {
        try
        {
          got.set(q.poll(0));             // 0 waits until an item arrives
        }
        catch (InterruptedException e)
        {
          got.set("interrupted");
        }
        done.countDown();
      }
    }, "BoundedWorkQueueTest-poll");
    t.start();
    assertTrue(q.offer("x"));
    assertTrue(done.await(5, TimeUnit.SECONDS));
    assertEquals("x", got.get());
  }

  @Test
  public void closeWakesAWaitingPoll()
    throws Exception
  {
    final BoundedWorkQueue<String> q = new BoundedWorkQueue<String>(1);
    final AtomicReference<String> got = new AtomicReference<String>("unset");
    final CountDownLatch done = new CountDownLatch(1);
    Thread t = new Thread(new Runnable()
    {
      @Override
      public void run()
      {
        try
        {
          got.set(q.poll(0));
        }
        catch (InterruptedException e)
        {
          got.set("interrupted");
        }
        done.countDown();
      }
    }, "BoundedWorkQueueTest-close");
    t.start();
    q.close();
    assertTrue(done.await(5, TimeUnit.SECONDS));
    assertNull(got.get());
  }

  @Test
  public void anInterruptEndsAWaitingPoll()
    throws Exception
  {
    final BoundedWorkQueue<String> q = new BoundedWorkQueue<String>(1);
    final AtomicReference<String> got = new AtomicReference<String>("unset");
    final CountDownLatch done = new CountDownLatch(1);
    Thread t = new Thread(new Runnable()
    {
      @Override
      public void run()
      {
        try
        {
          got.set(q.poll(0));
        }
        catch (InterruptedException e)
        {
          got.set("interrupted");
        }
        done.countDown();
      }
    }, "BoundedWorkQueueTest-interrupt");
    t.start();
    t.interrupt();
    assertTrue(done.await(5, TimeUnit.SECONDS));
    // interrupted before it waited or while it waited, the poll ends the same way
    assertEquals("interrupted", got.get());
  }

  @Test
  public void aDropIsLoggedFirstAndThenEveryHundredth()
  {
    assertFalse(BoundedWorkQueue.logDrop(0));
    assertTrue(BoundedWorkQueue.logDrop(1));
    assertFalse(BoundedWorkQueue.logDrop(2));
    assertFalse(BoundedWorkQueue.logDrop(99));
    assertTrue(BoundedWorkQueue.logDrop(100));
    assertFalse(BoundedWorkQueue.logDrop(101));
    assertTrue(BoundedWorkQueue.logDrop(200));
  }
}
