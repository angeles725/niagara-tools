/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.ArrayList;
import java.util.Collections;
import java.util.List;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.RejectedExecutionException;
import java.util.concurrent.ThreadFactory;
import java.util.concurrent.ThreadPoolExecutor;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicInteger;

import org.junit.After;
import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link BoundedExecutor}; run it with {@code toolbelt/run-pure-test.sh --all <rt dir>}. */
public class BoundedExecutorTest
{
  /** Names threads like {@code ConcurrencyUtil.defaultThreadFactory(prefix)}: the prefix, then a counter. */
  private static ThreadFactory named(final String prefix)
  {
    final AtomicInteger n = new AtomicInteger();
    return new ThreadFactory()
    {
      @Override
      public Thread newThread(Runnable r)
      {
        Thread t = new Thread(r, prefix + "-" + n.incrementAndGet());
        t.setDaemon(true);
        return t;
      }
    };
  }

  private ThreadPoolExecutor executor;

  @After
  public void stop()
  {
    if (executor != null) executor.shutdownNow();
  }

  @Test
  public void aFullQueueRefusesTheNextTaskAndNeverRunsIt()
    throws Exception
  {
    executor = BoundedExecutor.singleThread(1, 1000L, named("ModuleA-test"));
    final CountDownLatch release = new CountDownLatch(1);
    final CountDownLatch firstRunning = new CountDownLatch(1);
    final List<String> ran = Collections.synchronizedList(new ArrayList<String>());
    executor.execute(new Runnable()                 // takes the one thread and holds it
    {
      @Override
      public void run()
      {
        firstRunning.countDown();
        await(release);
        ran.add("a");
      }
    });
    assertTrue(firstRunning.await(5, TimeUnit.SECONDS));
    executor.execute(task(ran, "b"));               // fills the one queue slot
    try
    {
      executor.execute(task(ran, "c"));             // nowhere to go
      fail("a third task was accepted");
    }
    catch (RejectedExecutionException expected)
    {
      assertEquals(1, executor.getQueue().size());
    }
    release.countDown();
    executor.shutdown();
    assertTrue(executor.awaitTermination(5, TimeUnit.SECONDS));
    assertEquals(java.util.Arrays.asList("a", "b"), ran);     // c never ran, a and b ran in order
  }

  @Test
  public void tasksNeverRunTwoAtATime()
    throws Exception
  {
    executor = BoundedExecutor.singleThread(10, 1000L, named("ModuleA-test"));
    final AtomicInteger now = new AtomicInteger();
    final AtomicInteger most = new AtomicInteger();
    for (int i = 0; i < 6; i++)
    {
      executor.execute(new Runnable()
      {
        @Override
        public void run()
        {
          int running = now.incrementAndGet();
          most.set(Math.max(most.get(), running));
          try
          {
            Thread.sleep(5);
          }
          catch (InterruptedException e)
          {
            Thread.currentThread().interrupt();
          }
          now.decrementAndGet();
        }
      });
    }
    executor.shutdown();
    assertTrue(executor.awaitTermination(5, TimeUnit.SECONDS));
    assertEquals(1, most.get());
  }

  @Test
  public void theThreadCarriesTheNameTheFactoryGave()
    throws Exception
  {
    executor = BoundedExecutor.singleThread(2, 1000L, named("ModuleA-test"));
    final List<String> names = Collections.synchronizedList(new ArrayList<String>());
    executor.execute(new Runnable()
    {
      @Override
      public void run()
      {
        names.add(Thread.currentThread().getName());
      }
    });
    executor.shutdown();
    assertTrue(executor.awaitTermination(5, TimeUnit.SECONDS));
    assertEquals(1, names.size());
    assertTrue(names.get(0), names.get(0).startsWith("ModuleA-test-"));
  }

  @Test
  public void theIdleThreadExitsAfterTheKeepAlive()
    throws Exception
  {
    executor = BoundedExecutor.singleThread(2, 30L, named("ModuleA-test"));
    final CountDownLatch done = new CountDownLatch(1);
    executor.execute(new Runnable()
    {
      @Override
      public void run()
      {
        done.countDown();
      }
    });
    assertTrue(done.await(5, TimeUnit.SECONDS));
    long deadline = System.nanoTime() + TimeUnit.SECONDS.toNanos(5);
    while (executor.getPoolSize() > 0 && System.nanoTime() < deadline) Thread.sleep(10);
    assertEquals("the idle thread is still alive", 0, executor.getPoolSize());
    // a later task starts a new thread: the executor is not shut down
    final CountDownLatch again = new CountDownLatch(1);
    executor.execute(new Runnable()
    {
      @Override
      public void run()
      {
        again.countDown();
      }
    });
    assertTrue(again.await(5, TimeUnit.SECONDS));
  }

  @Test
  public void aSizeAFactoryAndAKeepAliveThatCannotWorkAreRefused()
  {
    ThreadFactory factory = named("ModuleA-test");
    try
    {
      BoundedExecutor.singleThread(0, 1000L, factory);
      fail("capacity 0 accepted");
    }
    catch (IllegalArgumentException expected)
    {
      assertEquals("capacity must be at least 1: 0", expected.getMessage());
    }
    try
    {
      BoundedExecutor.singleThread(1, 0L, factory);
      fail("keep-alive 0 accepted");
    }
    catch (IllegalArgumentException expected)
    {
      assertEquals("keepAliveMillis must be at least 1: 0", expected.getMessage());
    }
    try
    {
      BoundedExecutor.singleThread(1, 1000L, null);
      fail("a null factory accepted");
    }
    catch (NullPointerException expected)
    {
      assertEquals("factory", expected.getMessage());
    }
  }

  private static Runnable task(final List<String> ran, final String name)
  {
    return new Runnable()
    {
      @Override
      public void run()
      {
        ran.add(name);
      }
    };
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
