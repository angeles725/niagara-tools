/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

/** ModuleAGate — whether the service may work, zero-Baja so a plain JUnit test runs it without a station. */
public final class ModuleAGate
{
  private volatile boolean started;

  public void start() { started = true; }

  public void stop() { started = false; }

  /** True between {@link #start()} and {@link #stop()} while the service is {@code operational}. */
  public boolean mayWork(boolean operational)
  {
    return started && operational;
  }
}
