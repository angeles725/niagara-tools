/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA;

import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.atomic.AtomicLong;
import java.util.logging.Level;
import java.util.logging.Logger;

import javax.baja.nre.annotations.NiagaraType;
import javax.baja.sys.BComponent;
import javax.baja.sys.BComponentEvent;
import javax.baja.sys.Context;
import javax.baja.sys.Subscriber;

import com.example.ModuleA.model.VisibleSet;

/**
 * BModuleAWatcher — watches the components a view shows, and only those: subscribe what is visible, unsubscribe
 * what leaves the view, release all of it in {@link #stopped()} (README.md of this template).
 *
 * <p>The three rules it keeps:</p>
 * <ul>
 *   <li><b>Subscribe the rows, depth 0.</b> {@link #show} takes the components the view displays and subscribes
 *   each at depth 0 in one batch call. It never subscribes a parent at a depth to reach a whole tree: a
 *   subscribed component is the expensive state, and the cost grows with every component under the parent.</li>
 *   <li><b>A bounded set.</b> {@link VisibleSet} holds at most {@code LIMIT} components; a longer view is cut and
 *   the rest counted ({@link #skipped}), not subscribed.</li>
 *   <li><b>Symmetry.</b> Every subscribe has its unsubscribe: {@link #show} releases what left the view,
 *   {@link #hide} releases all, and {@link #stopped()} releases all before {@code super.stopped()}. A
 *   subscriber nobody releases keeps its components subscribed and keeps this object reachable.</li>
 * </ul>
 *
 * <p>{@code event()} runs on the thread that changed the slot (the engine, a web thread, a Fox thread), not on a
 * thread of this class: it only counts and records, and anything slow goes to a worker
 * ({@code templates/background-worker}).</p>
 *
 * <p>[ev: code javax/baja/sys/Subscriber.java:44-56] [ev: code javax/baja/sys/Subscriber.java:220]
 * [ev: code javax/baja/sys/Subscriber.java:389-405] [ev: code BComponent.java:408-414]</p>
 */
@NiagaraType
public final class BModuleAWatcher
  extends BComponent
{
  /*
   * Pre-slotomatic state: the AUTO region is absent. The build runs :slotomatic before :jar.
   */

  /** The most components held at once. Size it to what one screen can show, not to what the station has. */
  public static final int LIMIT = 200;

  public BModuleAWatcher() {}

  ////////////////////////////////////////////////////////////////
  // Lifecycle
  ////////////////////////////////////////////////////////////////

  /** Makes the subscriber; nothing is subscribed until a view calls {@link #show}. Stays short. */
  @Override
  public void started()
    throws Exception
  {
    super.started();
    synchronized (lock)
    {
      subscriber = Subscriber.make(this::onEvent);
      visible = new VisibleSet<BComponent>(LIMIT);
    }
  }

  /**
   * Releases every subscription, then lets {@code super.stopped()} run last. A disable-enable cycle runs
   * {@code started()} again on this same object: nothing from the first run may be left subscribed.
   */
  @Override
  public void stopped()
    throws Exception
  {
    hide(null);
    synchronized (lock)
    {
      subscriber = null;
    }
    super.stopped();
  }

  ////////////////////////////////////////////////////////////////
  // The view's side
  ////////////////////////////////////////////////////////////////

  /**
   * The view shows these components now. Subscribes the ones that are new, depth 0, in one call, and unsubscribes
   * the ones that are gone. Call it from the thread that learns the view changed (a servlet request, a BOX
   * callback). A component that is not mounted is left out: it has no space to subscribe in.
   */
  public void show(BComponent[] shown, Context cx)
  {
    List<BComponent> mounted = new ArrayList<BComponent>(shown.length);
    for (BComponent c : shown)
      if (c != null && c.isMounted()) mounted.add(c);
    synchronized (lock)
    {
      if (subscriber == null || !isRunning()) return;
      VisibleSet.Change<BComponent> change = visible.show(mounted);
      apply(change, cx);
    }
  }

  /** The view is closed or hidden: release everything it held. Safe to call twice and from {@link #stopped()}. */
  public void hide(Context cx)
  {
    synchronized (lock)
    {
      if (subscriber == null) return;
      apply(visible.hideAll(), cx);
    }
  }

  /** The components held now. */
  public int watchCount()
  {
    synchronized (lock)
    {
      return visible == null ? 0 : visible.size();
    }
  }

  /** The components of the last view that were over {@link #LIMIT} and so are not watched. */
  public int skipped()
  {
    synchronized (lock)
    {
      return visible == null ? 0 : visible.skipped();
    }
  }

  /** The property changes seen since this object was made. */
  public long events()
  {
    return events.get();
  }

  /** The last changed slot as {@code <component>.<slot>}, or null. */
  public String lastChange()
  {
    return lastChange;
  }

  ////////////////////////////////////////////////////////////////
  // Subscriber side
  ////////////////////////////////////////////////////////////////

  /** The caller holds {@code lock}: the subscribe and unsubscribe calls of two views never interleave. */
  private void apply(VisibleSet.Change<BComponent> change, Context cx)
  {
    if (!change.toUnsubscribe.isEmpty())
      subscriber.unsubscribe(change.toUnsubscribe.toArray(new BComponent[0]), cx);
    if (!change.toSubscribe.isEmpty())
      subscriber.subscribe(change.toSubscribe.toArray(new BComponent[0]), 0, cx);
    if (LOG.isLoggable(Level.FINE))
      LOG.fine("watching " + visible.size() + " (+" + change.toSubscribe.size() + " -" + change.toUnsubscribe.size()
        + ", skipped " + visible.skipped() + ")");
  }

  /** The subscriber's callback; the default mask is the property events. Short: it counts and records. */
  private void onEvent(BComponentEvent event)
  {
    if (event.getId() != BComponentEvent.PROPERTY_CHANGED) return;
    events.incrementAndGet();
    lastChange = event.getSourceComponent().getName() + "." + event.getSlotName();
  }

  ////////////////////////////////////////////////////////////////
  // Fields
  ////////////////////////////////////////////////////////////////

  private static final Logger LOG = Logger.getLogger("ModuleA.watcher");

  /** Guards {@code subscriber} and {@code visible}. A private lock: never {@code synchronized (this)}. */
  private final Object lock = new Object();
  private final AtomicLong events = new AtomicLong();

  private Subscriber subscriber;
  private VisibleSet<BComponent> visible;
  private volatile String lastChange;
}
