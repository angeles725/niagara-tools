/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.kitCommon.model;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertTrue;

import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicReference;
import org.junit.Test;

/** Pure JUnit test for {@link BoundedExecutor}: a named thread, a bounded queue and a lifecycle. */
public class BoundedExecutorTest
{
  @Test
  public void aTaskRunsOnTheNamedThread() throws Exception
  {
    BoundedExecutor ex = BoundedExecutor.start("kit-test-", 2);
    try
    {
      AtomicReference<String> name = new AtomicReference<String>();
      CountDownLatch done = new CountDownLatch(1);
      assertTrue(ex.execute(() -> { name.set(Thread.currentThread().getName()); done.countDown(); }));
      assertTrue(done.await(5, TimeUnit.SECONDS));
      assertTrue(name.get(), name.get().startsWith("kit-test-"));
    }
    finally
    {
      ex.stop();
    }
  }

  @Test
  public void aFullQueueRefusesTheNextTaskInsteadOfGrowing() throws Exception
  {
    BoundedExecutor ex = BoundedExecutor.start("kit-full-", 1);
    CountDownLatch release = new CountDownLatch(1);
    CountDownLatch started = new CountDownLatch(1);
    try
    {
      assertTrue(ex.execute(() -> { started.countDown(); await(release); }));
      assertTrue(started.await(5, TimeUnit.SECONDS));
      assertTrue("one waits in the queue", ex.execute(() -> { }));
      assertFalse("the queue is full: refused, never queued", ex.execute(() -> { }));
    }
    finally
    {
      release.countDown();
      ex.stop();
    }
  }

  @Test
  public void aStoppedExecutorRefusesAndStopIsRepeatable()
  {
    BoundedExecutor ex = BoundedExecutor.start("kit-stop-", 1);
    assertTrue(ex.isRunning());
    ex.stop();
    ex.stop();
    assertFalse(ex.isRunning());
    assertFalse(ex.execute(() -> { }));
  }

  @Test
  public void theCapacityIsAtLeastOne()
  {
    BoundedExecutor ex = BoundedExecutor.start("kit-min-", 0);
    try
    {
      assertEquals(1, ex.capacity());
    }
    finally
    {
      ex.stop();
    }
  }

  private static void await(CountDownLatch latch)
  {
    try
    {
      latch.await(5, TimeUnit.SECONDS);
    }
    catch (InterruptedException e)
    {
      Thread.currentThread().interrupt();
    }
  }
}
