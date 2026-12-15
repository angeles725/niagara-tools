/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.concurrent.ExecutorService;
import java.util.concurrent.TimeUnit;

/**
 * ShutdownWait — shut an executor down with a bound the module chooses, zero-Baja so a plain JUnit test runs it
 * without a station (README.md of this template).
 *
 * <p>{@code ExecutorUtil.shutdown(service)} is {@code shutdown()}, a wait of 10 seconds, {@code shutdownNow()} and
 * a second wait of 10 seconds: up to 20 seconds with the engine's {@code stopped()} callback held. This is the same
 * three steps with the wait as an argument: the worst case is {@code 2 * graceMillis}. A task that ends when it is
 * interrupted costs one grace period at most; a task that ignores the interrupt makes the answer false and the
 * caller logs it, instead of waiting for it.</p>
 */
public final class ShutdownWait
{
  private ShutdownWait() {}

  /**
   * Stops accepting tasks, waits up to {@code graceMillis} for the running and queued ones, interrupts what is
   * left ({@code shutdownNow()}), and waits up to {@code graceMillis} again. True when the executor has
   * terminated. False when a task is still running after both waits, or when this thread was interrupted: the
   * tasks are cancelled in that case too and the thread's interrupt flag is left set.
   */
  public static boolean within(ExecutorService service, long graceMillis)
  {
    if (service == null) throw new NullPointerException("service");
    if (graceMillis < 1) throw new IllegalArgumentException("graceMillis must be at least 1: " + graceMillis);
    service.shutdown();
    try
    {
      if (service.awaitTermination(graceMillis, TimeUnit.MILLISECONDS)) return true;
      service.shutdownNow();
      return service.awaitTermination(graceMillis, TimeUnit.MILLISECONDS);
    }
    catch (InterruptedException interrupted)
    {
      service.shutdownNow();
      Thread.currentThread().interrupt();
      return false;
    }
  }
}
