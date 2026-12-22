/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.ArrayDeque;

import org.junit.Test;
import static org.junit.Assert.*;

/** What each {@link FullPolicy} does with "c" offered to a full store holding "a", "b". */
public class FullPolicyTest
{
  @Test
  public void eachPolicyDecidesWhichItemIsLostWhenTheQueueIsFull()
  {
    assertEquals("DROPPED_NEW [a, b] dropped=1 refused=0", offerToFull(FullPolicy.DROP_NEW));
    assertEquals("ADDED_DROPPING_OLDEST [b, c] dropped=1 refused=0", offerToFull(FullPolicy.DROP_OLDEST));
    assertEquals("REFUSED [a, b] dropped=0 refused=1", offerToFull(FullPolicy.REFUSE));
  }

  private static String offerToFull(FullPolicy policy)
  {
    final ArrayDeque<String> items = new ArrayDeque<String>();
    BoundedOffer.Store<String> store = new BoundedOffer.Store<String>()
    {
      @Override
      public boolean tryAdd(String item)
      {
        if (items.size() >= 2) return false;
        items.addLast(item);
        return true;
      }

      @Override
      public boolean dropOldest()
      {
        return items.pollFirst() != null;
      }
    };
    items.add("a");
    items.add("b");
    BoundedOffer<String> offer = new BoundedOffer<String>(policy);
    BoundedOffer.Result result = offer.offer(store, "c");
    return result + " " + items + " dropped=" + offer.dropped() + " refused=" + offer.refused();
  }
}
