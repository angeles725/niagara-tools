/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.concurrent.CountDownLatch;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.ThreadFactory;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicBoolean;

import org.junit.After;
import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link ShutdownWait}; run it with {@code toolbelt/run-pure-test.sh --all <rt dir>}. */
public class ShutdownWaitTest
{
  private static final ThreadFactory DAEMON = new ThreadFactory()
  {
    @Override
    public Thread newThread(Runnable r)
    {
      Thread t = new Thread(r, "ModuleA-shutdown-test");
      t.setDaemon(true);
      return t;
    }
  };

  private final AtomicBoolean stubborn = new AtomicBoolean(true);

  @After
  public void release()
  {
    stubborn.set(false);                        // lets a task that ignores interrupts end
    Thread.interrupted();
  }

  @Test
  public void anIdleExecutorStopsAtOnce()
  {
    ExecutorService service = Executors.newSingleThreadExecutor(DAEMON);
    long start = System.nanoTime();
    assertTrue(ShutdownWait.within(service, 1000L));
    assertTrue(service.isTerminated());
    assertTrue("took " + elapsedMillis(start) + " ms", elapsedMillis(start) < 500L);
  }

  @Test
  public void aTaskThatEndsWhenInterruptedIsInterruptedAfterTheGracePeriod()
    throws Exception
  {
    ExecutorService service = Executors.newSingleThreadExecutor(DAEMON);
    final CountDownLatch running = new CountDownLatch(1);
    final CountDownLatch sawInterrupt = new CountDownLatch(1);
    service.execute(new Runnable()
    {
      @Override
      public void run()
      {
        running.countDown();
        try
        {
          Thread.sleep(60000L);
        }
        catch (InterruptedException e)
        {
          sawInterrupt.countDown();
        }
      }
    });
    assertTrue(running.await(5, TimeUnit.SECONDS));
    long start = System.nanoTime();
    assertTrue(ShutdownWait.within(service, 100L));
    assertTrue(sawInterrupt.await(5, TimeUnit.SECONDS));
    long took = elapsedMillis(start);
    assertTrue("took " + took + " ms, less than the grace period", took >= 100L);
    assertTrue("took " + took + " ms", took < 2000L);
  }

  @Test
  public void aTaskThatIgnoresTheInterruptIsGivenUpOnWithinTwiceTheGracePeriod()
    throws Exception
  {
    ExecutorService service = Executors.newSingleThreadExecutor(DAEMON);
    final CountDownLatch running = new CountDownLatch(1);
    service.execute(new Runnable()
    {
      @Override
      public void run()
      {
        running.countDown();
        while (stubborn.get())
        {
          // never looks at the interrupt flag
        }
      }
    });
    assertTrue(running.await(5, TimeUnit.SECONDS));
    long start = System.nanoTime();
    assertFalse(ShutdownWait.within(service, 100L));
    long took = elapsedMillis(start);
    assertTrue("took " + took + " ms, less than twice the grace period", took >= 200L);
    assertTrue("took " + took + " ms", took < 3000L);
    assertTrue(service.isShutdown());
    assertFalse(service.isTerminated());
  }

  @Test
  public void anInterruptedCallerStopsWaitingKeepsTheFlagAndStillCancelsTheTasks()
    throws Exception
  {
    ExecutorService service = Executors.newSingleThreadExecutor(DAEMON);
    final CountDownLatch running = new CountDownLatch(1);
    final CountDownLatch sawInterrupt = new CountDownLatch(1);
    service.execute(new Runnable()
    {
      @Override
      public void run()
      {
        running.countDown();
        try
        {
          Thread.sleep(60000L);
        }
        catch (InterruptedException e)
        {
          sawInterrupt.countDown();
        }
      }
    });
    assertTrue(running.await(5, TimeUnit.SECONDS));
    Thread.currentThread().interrupt();
    assertFalse(ShutdownWait.within(service, 5000L));
    assertTrue(Thread.currentThread().isInterrupted());
    assertTrue(service.isShutdown());
    Thread.interrupted();                       // the wait below is not the one under test
    assertTrue(sawInterrupt.await(5, TimeUnit.SECONDS));
  }

  @Test
  public void aGracePeriodBelowOneAndANullServiceAreRefused()
  {
    try
    {
      ShutdownWait.within(Executors.newSingleThreadExecutor(DAEMON), 0L);
      fail("grace 0 accepted");
    }
    catch (IllegalArgumentException expected)
    {
      assertEquals("graceMillis must be at least 1: 0", expected.getMessage());
    }
    try
    {
      ShutdownWait.within(null, 100L);
      fail("null accepted");
    }
    catch (NullPointerException expected)
    {
      assertEquals("service", expected.getMessage());
    }
  }

  private static long elapsedMillis(long startNanos)
  {
    return TimeUnit.NANOSECONDS.toMillis(System.nanoTime() - startNanos);
  }
}
