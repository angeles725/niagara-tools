/*
 * Copyright 2026 Angeles. All Rights Reserved.
 */
package com.angeles.RuntimeLab.model;

import org.junit.Test;
import static org.junit.Assert.*;

/** Pure test for {@link ThreadLog}: one "site=thread" entry per call, newest last, bounded. Zero-Baja. */
public class ThreadLogTest
{
  @Test
  public void anEmptyLogGetsOneEntry()
  {
    assertEquals("changed=Web-1", ThreadLog.record("", "changed", "Web-1", 4));
  }

  @Test
  public void entriesAreAppendedNewestLastWithASemicolon()
  {
    String log = ThreadLog.record("changed=Web-1", "timer", "Clock-2", 4);
    assertEquals("changed=Web-1;timer=Clock-2", log);
  }

  @Test
  public void aFullLogDropsItsOldestEntry()
  {
    String log = ThreadLog.record("a=1;b=2", "c", "3", 2);
    assertEquals("b=2;c=3", log);
  }

  @Test
  public void aNullLogIsEmpty()
  {
    assertEquals("x=T", ThreadLog.record(null, "x", "T", 3));
  }

  @Test
  public void aNullThreadNameIsRecordedAsUnknown()
  {
    assertEquals("x=unknown", ThreadLog.record("", "x", null, 3));
  }

  @Test
  public void aLimitBelowOneKeepsTheLatestEntryOnly()
  {
    assertEquals("b=2", ThreadLog.record("a=1", "b", "2", 0));
  }

  @Test
  public void theSeparatorInANameCannotSplitAnEntry()
  {
    assertEquals("x=a_b", ThreadLog.record("", "x", "a;b", 3));
  }
}
