/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.io.IOException;
import java.util.ArrayList;
import java.util.List;

import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link StopSequence}; run it with {@code toolbelt/run-pure-test.sh --all <rt dir>}. */
public class StopSequenceTest
{
  private static StopSequence.Step record(final List<String> log, final String name)
  {
    return new StopSequence.Step()
    {
      @Override
      public void run()
      {
        log.add(name);
      }
    };
  }

  private static StopSequence.Step failing(final List<String> log, final String name, final Exception e)
  {
    return new StopSequence.Step()
    {
      @Override
      public void run()
        throws Exception
      {
        log.add(name);
        throw e;
      }
    };
  }

  @Test
  public void stepsRunInTheOrderTheyWereAdded()
  {
    List<String> log = new ArrayList<String>();
    List<StopSequence.Outcome> outcomes = new StopSequence()
      .step("timers", record(log, "timers"))
      .step("executors", record(log, "executors"))
      .step("subscriptions", record(log, "subscriptions"))
      .run();
    assertEquals(java.util.Arrays.asList("timers", "executors", "subscriptions"), log);
    assertEquals(3, outcomes.size());
    for (StopSequence.Outcome o : outcomes) assertTrue(o.name, o.ok());
    assertEquals("timers", outcomes.get(0).name);
    assertEquals("subscriptions", outcomes.get(2).name);
    assertEquals("timers ok; executors ok; subscriptions ok", StopSequence.summary(outcomes));
  }

  @Test
  public void aStepThatThrowsDoesNotStopTheStepsAfterIt()
  {
    List<String> log = new ArrayList<String>();
    List<StopSequence.Outcome> outcomes = new StopSequence()
      .step("timers", failing(log, "timers", new IllegalStateException("ticket already gone")))
      .step("executors", record(log, "executors"))
      .step("subscriptions", failing(log, "subscriptions", new IOException("link down")))
      .run();
    assertEquals(java.util.Arrays.asList("timers", "executors", "subscriptions"), log);
    assertFalse(outcomes.get(0).ok());
    assertEquals("java.lang.IllegalStateException: ticket already gone", outcomes.get(0).error);
    assertTrue(outcomes.get(1).ok());
    assertNull(outcomes.get(1).error);
    assertEquals("java.io.IOException: link down", outcomes.get(2).error);
    assertEquals("timers failed: java.lang.IllegalStateException: ticket already gone; executors ok; "
      + "subscriptions failed: java.io.IOException: link down", StopSequence.summary(outcomes));
  }

  @Test
  public void aSecondRunDoesNothing()
  {
    List<String> log = new ArrayList<String>();
    StopSequence seq = new StopSequence().step("timers", record(log, "timers"));
    assertEquals(1, seq.run().size());
    assertTrue(seq.run().isEmpty());
    assertEquals(java.util.Collections.singletonList("timers"), log);
  }

  @Test
  public void anInterruptedStepKeepsTheThreadsInterruptFlag()
  {
    List<String> log = new ArrayList<String>();
    try
    {
      List<StopSequence.Outcome> outcomes = new StopSequence()
        .step("executors", failing(log, "executors", new InterruptedException("stopped while waiting")))
        .step("subscriptions", record(log, "subscriptions"))
        .run();
      assertEquals(java.util.Arrays.asList("executors", "subscriptions"), log);
      assertFalse(outcomes.get(0).ok());
      assertTrue(Thread.currentThread().isInterrupted());
    }
    finally
    {
      Thread.interrupted();                     // leave the test thread clean
    }
  }

  @Test
  public void aStepNeedsANameAndABodyAndANameIsUsedOnce()
  {
    StopSequence seq = new StopSequence().step("timers", record(new ArrayList<String>(), "timers"));
    try
    {
      seq.step("", record(new ArrayList<String>(), "x"));
      fail("an empty name accepted");
    }
    catch (IllegalArgumentException expected)
    {
      assertEquals("a step needs a name", expected.getMessage());
    }
    try
    {
      seq.step("timers", record(new ArrayList<String>(), "x"));
      fail("a repeated name accepted");
    }
    catch (IllegalArgumentException expected)
    {
      assertEquals("step already added: timers", expected.getMessage());
    }
    try
    {
      seq.step("links", null);
      fail("a null body accepted");
    }
    catch (NullPointerException expected)
    {
      assertEquals("step", expected.getMessage());
    }
    assertEquals(1, seq.run().size());          // the refused steps were not added
  }
}
