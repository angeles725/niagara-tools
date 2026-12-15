/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.ArrayDeque;
import java.util.Arrays;
import java.util.Collections;

import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link BoundedOffer}; run it with {@code toolbelt/run-pure-test.sh --all <rt dir>}. */
public class BoundedOfferTest
{
  /** A store of at most {@code capacity} items, the way {@code Queue(n)} is: a full store refuses. */
  private static class FakeStore
    implements BoundedOffer.Store<String>
  {
    FakeStore(int capacity)
    {
      this.capacity = capacity;
    }

    @Override
    public boolean tryAdd(String item)
    {
      if (items.size() >= capacity) return false;
      items.addLast(item);
      return true;
    }

    @Override
    public boolean dropOldest()
    {
      return items.pollFirst() != null;
    }

    final int capacity;
    final ArrayDeque<String> items = new ArrayDeque<String>();
  }

  private static void fill(BoundedOffer<String> offer, FakeStore store, String... items)
  {
    for (String item : items) offer.offer(store, item);
  }

  @Test
  public void anItemThatFitsIsAddedAndNothingIsCounted()
  {
    BoundedOffer<String> offer = new BoundedOffer<String>(FullPolicy.DROP_NEW);
    FakeStore store = new FakeStore(2);
    assertEquals(BoundedOffer.Result.ADDED, offer.offer(store, "a"));
    assertEquals(BoundedOffer.Result.ADDED, offer.offer(store, "b"));
    assertEquals(Arrays.asList("a", "b"), Arrays.asList(store.items.toArray()));
    assertEquals(0L, offer.dropped());
    assertEquals(0L, offer.refused());
  }

  @Test
  public void dropNewKeepsTheOldItemsAndCountsTheNewOne()
  {
    BoundedOffer<String> offer = new BoundedOffer<String>(FullPolicy.DROP_NEW);
    FakeStore store = new FakeStore(2);
    fill(offer, store, "a", "b");
    assertEquals(BoundedOffer.Result.DROPPED_NEW, offer.offer(store, "c"));
    assertEquals(Arrays.asList("a", "b"), Arrays.asList(store.items.toArray()));
    assertEquals(1L, offer.dropped());
    assertEquals(0L, offer.refused());
  }

  @Test
  public void dropOldestMakesRoomForTheNewItemAndCountsTheOldOne()
  {
    BoundedOffer<String> offer = new BoundedOffer<String>(FullPolicy.DROP_OLDEST);
    FakeStore store = new FakeStore(2);
    fill(offer, store, "a", "b");
    assertEquals(BoundedOffer.Result.ADDED_DROPPING_OLDEST, offer.offer(store, "c"));
    assertEquals(Arrays.asList("b", "c"), Arrays.asList(store.items.toArray()));
    assertEquals(1L, offer.dropped());
    assertEquals(0L, offer.refused());
  }

  @Test
  public void dropOldestAddsPlainlyWhenTheConsumerEmptiedTheStoreInBetween()
  {
    // the store reports full on the first add; by the time the oldest is dropped there is none left to drop
    final FakeStore store = new FakeStore(1)
    {
      boolean first = true;

      @Override
      public boolean tryAdd(String item)
      {
        if (first)
        {
          first = false;
          return false;
        }
        return super.tryAdd(item);
      }

      @Override
      public boolean dropOldest()
      {
        return false;
      }
    };
    BoundedOffer<String> offer = new BoundedOffer<String>(FullPolicy.DROP_OLDEST);
    assertEquals(BoundedOffer.Result.ADDED, offer.offer(store, "a"));
    assertEquals(0L, offer.dropped());
    assertEquals(Collections.singletonList("a"), Arrays.asList(store.items.toArray()));
  }

  @Test
  public void dropOldestGivesUpTheNewItemWhenAnotherProducerTookTheRoom()
  {
    // the add after the drop fails too: both the evicted item and the new one are lost, and both are counted
    final FakeStore store = new FakeStore(1)
    {
      @Override
      public boolean tryAdd(String item)
      {
        return false;
      }

      @Override
      public boolean dropOldest()
      {
        return true;
      }
    };
    BoundedOffer<String> offer = new BoundedOffer<String>(FullPolicy.DROP_OLDEST);
    assertEquals(BoundedOffer.Result.DROPPED_NEW, offer.offer(store, "a"));
    assertEquals(2L, offer.dropped());
  }

  @Test
  public void refuseHandsTheItemBackAndCountsARefusalNotADrop()
  {
    BoundedOffer<String> offer = new BoundedOffer<String>(FullPolicy.REFUSE);
    FakeStore store = new FakeStore(1);
    fill(offer, store, "a");
    assertEquals(BoundedOffer.Result.REFUSED, offer.offer(store, "b"));
    assertEquals(Collections.singletonList("a"), Arrays.asList(store.items.toArray()));
    assertEquals(0L, offer.dropped());
    assertEquals(1L, offer.refused());
  }

  @Test
  public void aLossIsLoggedFirstAndThenEveryHundredth()
  {
    assertFalse(BoundedOffer.logThis(0L));
    assertTrue(BoundedOffer.logThis(1L));
    assertFalse(BoundedOffer.logThis(2L));
    assertFalse(BoundedOffer.logThis(99L));
    assertTrue(BoundedOffer.logThis(100L));
    assertFalse(BoundedOffer.logThis(101L));
  }

  @Test
  public void aNullPolicyOrItemIsRefusedAndNothingIsCounted()
  {
    try
    {
      new BoundedOffer<String>(null);
      fail("a null policy accepted");
    }
    catch (NullPointerException expected)
    {
      assertEquals("policy", expected.getMessage());
    }
    BoundedOffer<String> offer = new BoundedOffer<String>(FullPolicy.DROP_NEW);
    FakeStore store = new FakeStore(1);
    try
    {
      offer.offer(store, null);
      fail("a null item accepted");
    }
    catch (NullPointerException expected)
    {
      assertEquals(0, store.items.size());
      assertEquals(0L, offer.dropped());
      assertEquals(0L, offer.refused());
    }
  }
}
