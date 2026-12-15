/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.Arrays;
import java.util.Collections;
import java.util.List;

import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link VisibleSet}; run it with {@code toolbelt/run-pure-test.sh --all <rt dir>}. */
public class VisibleSetTest
{
  private static List<String> list(String... items)
  {
    return Arrays.asList(items);
  }

  @Test
  public void theFirstViewSubscribesWhatIsVisibleAndNothingElse()
  {
    VisibleSet<String> set = new VisibleSet<String>(10);
    VisibleSet.Change<String> change = set.show(list("a", "b", "c"));
    assertEquals(list("a", "b", "c"), change.toSubscribe);
    assertEquals(Collections.<String>emptyList(), change.toUnsubscribe);
    assertEquals(3, set.size());
    assertEquals(0, set.skipped());
  }

  @Test
  public void aScrollSubscribesTheNewRowsAndReleasesTheOnesThatLeft()
  {
    VisibleSet<String> set = new VisibleSet<String>(10);
    set.show(list("a", "b", "c"));
    VisibleSet.Change<String> change = set.show(list("b", "c", "d"));
    assertEquals(list("d"), change.toSubscribe);
    assertEquals(list("a"), change.toUnsubscribe);
    assertEquals(3, set.size());
  }

  @Test
  public void theSameViewAgainChangesNothing()
  {
    VisibleSet<String> set = new VisibleSet<String>(10);
    set.show(list("a", "b"));
    VisibleSet.Change<String> change = set.show(list("b", "a"));
    assertTrue(change.isEmpty());
    assertEquals(2, set.size());
  }

  @Test
  public void aViewPastTheLimitSubscribesTheFirstRowsAndCountsTheRest()
  {
    VisibleSet<String> set = new VisibleSet<String>(3);
    VisibleSet.Change<String> change = set.show(list("a", "b", "c", "d", "e"));
    assertEquals(list("a", "b", "c"), change.toSubscribe);
    assertEquals(3, set.size());
    assertEquals(3, set.limit());
    assertEquals(2, set.skipped());
    // a shorter view clears the count
    set.show(list("a"));
    assertEquals(0, set.skipped());
  }

  @Test
  public void aRepeatedItemCountsOnce()
  {
    VisibleSet<String> set = new VisibleSet<String>(2);
    VisibleSet.Change<String> change = set.show(list("a", "a", "b", "b"));
    assertEquals(list("a", "b"), change.toSubscribe);
    assertEquals(0, set.skipped());
  }

  @Test
  public void hideAllReleasesEverythingInOrderAndAShowAfterItSubscribesAgain()
  {
    VisibleSet<String> set = new VisibleSet<String>(10);
    set.show(list("a", "b"));
    VisibleSet.Change<String> change = set.hideAll();
    assertEquals(Collections.<String>emptyList(), change.toSubscribe);
    assertEquals(list("a", "b"), change.toUnsubscribe);
    assertEquals(0, set.size());
    assertTrue(set.hideAll().isEmpty());     // a second hide releases nothing
    // a re-enable starts from nothing: the rows are subscribed once, not stacked on the old ones
    assertEquals(list("a", "b"), set.show(list("a", "b")).toSubscribe);
  }

  @Test
  public void aBadLimitAndANullItemAreRefusedAndLeaveTheSetAsItWas()
  {
    try
    {
      new VisibleSet<String>(0);
      fail("limit 0 accepted");
    }
    catch (IllegalArgumentException expected)
    {
      assertEquals("limit must be at least 1: 0", expected.getMessage());
    }
    VisibleSet<String> set = new VisibleSet<String>(5);
    set.show(list("a"));
    try
    {
      set.show(Arrays.asList("b", null));
      fail("null accepted");
    }
    catch (NullPointerException expected)
    {
      assertEquals(1, set.size());
      assertEquals(list("a"), set.hideAll().toUnsubscribe);
    }
  }
}
