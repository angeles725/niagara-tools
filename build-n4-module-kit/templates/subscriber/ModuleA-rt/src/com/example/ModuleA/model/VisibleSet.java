/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.ArrayList;
import java.util.Collection;
import java.util.Collections;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Set;

/**
 * VisibleSet — what a subscriber holds right now, zero-Baja so a plain JUnit test runs it without a station
 * (README.md of this template).
 *
 * <p>A view tells the set which items it shows. The set answers with the difference from the last view: the items
 * to subscribe (new on screen) and the items to unsubscribe (gone from the screen). It never holds more than
 * {@code limit} items, so a view that is larger than that cannot become a subscription on every item of a tree;
 * the items past the limit are not subscribed and {@link #skipped} counts them.</p>
 *
 * <p>Not thread-safe: the caller holds one lock around {@link #show} or {@link #hideAll} and the subscribe calls
 * that follow, so two views cannot reach the subscriber out of order.</p>
 */
public final class VisibleSet<T>
{
  /** What to hand to the subscriber after one view: two lists, in the order the items were shown. */
  public static final class Change<T>
  {
    public final List<T> toSubscribe;
    public final List<T> toUnsubscribe;

    Change(List<T> toSubscribe, List<T> toUnsubscribe)
    {
      this.toSubscribe = Collections.unmodifiableList(toSubscribe);
      this.toUnsubscribe = Collections.unmodifiableList(toUnsubscribe);
    }

    /** True when the view needs no subscribe or unsubscribe call at all. */
    public boolean isEmpty()
    {
      return toSubscribe.isEmpty() && toUnsubscribe.isEmpty();
    }
  }

  /** A set of at most {@code limit} items; a limit below 1 is a programming error. */
  public VisibleSet(int limit)
  {
    if (limit < 1) throw new IllegalArgumentException("limit must be at least 1: " + limit);
    this.limit = limit;
  }

  /**
   * Replaces the held items with the first {@code limit} distinct items of {@code visible} and returns the
   * difference. A null item is a NullPointerException and leaves the set as it was.
   */
  public Change<T> show(Collection<? extends T> visible)
  {
    LinkedHashSet<T> next = new LinkedHashSet<T>();
    int over = 0;
    for (T item : visible)
    {
      if (item == null) throw new NullPointerException("item");
      if (next.contains(item)) continue;
      if (next.size() < limit) next.add(item);
      else over++;
    }
    List<T> subscribe = new ArrayList<T>();
    for (T item : next)
      if (!held.contains(item)) subscribe.add(item);
    List<T> unsubscribe = new ArrayList<T>();
    for (T item : held)
      if (!next.contains(item)) unsubscribe.add(item);
    held = next;
    skipped = over;
    return new Change<T>(subscribe, unsubscribe);
  }

  /** Releases everything held, for a hidden view and for {@code stopped()}; a second call releases nothing. */
  public Change<T> hideAll()
  {
    List<T> unsubscribe = new ArrayList<T>(held);
    held = new LinkedHashSet<T>();
    skipped = 0;
    return new Change<T>(new ArrayList<T>(), unsubscribe);
  }

  /** The items held now. */
  public int size()
  {
    return held.size();
  }

  public int limit()
  {
    return limit;
  }

  /** The items of the last view that were over the limit and so are not subscribed. */
  public int skipped()
  {
    return skipped;
  }

  private final int limit;
  private Set<T> held = new LinkedHashSet<T>();
  private int skipped;
}
