/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.ArrayList;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * StopSequence — the ordered steps of a component's {@code stopped()}, zero-Baja so a plain JUnit test runs it
 * without a station (README.md of this template).
 *
 * <p>The steps run in the order they were added. A step that throws does not stop the ones after it: one
 * ticket already gone must not leave an executor running and a subscriber registered. Each step's outcome is
 * returned, so {@code stopped()} logs which ones failed and why instead of losing the first exception. A sequence
 * runs once; a second {@link #run} does nothing, because {@code stopped()} on a component that is started again
 * builds a new sequence.</p>
 *
 * <p>An {@code Error} is not caught: the JVM is in trouble and the steps after it are the least of it.
 * An {@code InterruptedException} is caught and the thread's interrupt flag is set again, so the steps after it
 * and the caller see that the thread was interrupted.</p>
 */
public final class StopSequence
{
  /** One thing to release. May throw; the sequence reports it and goes on. */
  public interface Step
  {
    void run()
      throws Exception;
  }

  /** What one step did: {@code error} is null when it ran clean, else the exception as {@code toString()}. */
  public static final class Outcome
  {
    public final String name;
    public final String error;

    Outcome(String name, String error)
    {
      this.name = name;
      this.error = error;
    }

    public boolean ok()
    {
      return error == null;
    }
  }

  /** Adds a step at the end. The name is the one the report uses; a name is used once. */
  public StopSequence step(String name, Step step)
  {
    if (name == null || name.isEmpty()) throw new IllegalArgumentException("a step needs a name");
    if (step == null) throw new NullPointerException("step");
    if (steps.containsKey(name)) throw new IllegalArgumentException("step already added: " + name);
    steps.put(name, step);
    return this;
  }

  /** Runs every step once, in order, and returns one outcome per step; empty when it already ran. */
  public List<Outcome> run()
  {
    if (ran) return Collections.emptyList();
    ran = true;
    List<Outcome> outcomes = new ArrayList<Outcome>(steps.size());
    for (Map.Entry<String, Step> e : steps.entrySet())
    {
      String error = null;
      try
      {
        e.getValue().run();
      }
      catch (InterruptedException interrupted)
      {
        Thread.currentThread().interrupt();
        error = interrupted.toString();
      }
      catch (Exception failed)
      {
        error = failed.toString();
      }
      outcomes.add(new Outcome(e.getKey(), error));
    }
    return outcomes;
  }

  /** One line for the log: {@code timers ok; executors failed: <exception>; subscriptions ok}. */
  public static String summary(List<Outcome> outcomes)
  {
    StringBuilder sb = new StringBuilder();
    for (Outcome o : outcomes)
    {
      if (sb.length() > 0) sb.append("; ");
      sb.append(o.name).append(o.ok() ? " ok" : " failed: " + o.error);
    }
    return sb.toString();
  }

  private final Map<String, Step> steps = new LinkedHashMap<String, Step>();
  private boolean ran;
}
