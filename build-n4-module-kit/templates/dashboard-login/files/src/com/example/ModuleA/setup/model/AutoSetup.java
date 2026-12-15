/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.setup.model;

import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Collection;
import java.util.Collections;
import java.util.Deque;
import java.util.List;
import java.util.function.Function;
import java.util.function.Predicate;

/**
 * AutoSetup — the Baja-free rules of the commissioning BModuleAService does by itself at station start when its
 * {@code autoSetup} slot is true: the alarm classes the module's points name, the dashboard servlet (one
 * instance) and the wire-sheet positions of its own components. AutoSetupActivator applies them; nothing here
 * touches a station.
 *
 * <p>It only adds what is missing: an existing alarm class, servlet or {@code wsAnnotation} is never changed, so
 * whatever the integrator did in Workbench (a moved glyph, a renamed recipient, a servlet in another folder)
 * stays.</p>
 */
public final class AutoSetup
{
  /** The warning-level alarm class; name the points' alarm extensions after it. */
  public static final String CLASS_WARNING = "ModuleA_Warning";
  /** The alarm-level alarm class; name the points' alarm extensions after it. */
  public static final String CLASS_ALARM = "ModuleA_Alarm";
  /** The classes, in the order they are created and placed. */
  public static final List<String> CLASSES =
      Collections.unmodifiableList(Arrays.asList(CLASS_WARNING, CLASS_ALARM));

  /** Type spec of the dashboard servlet (the -ux module; resolved by name, the rt module cannot import it). */
  public static final String SERVLET_TYPE = "ModuleA:ModuleAServlet";
  /** Slot name of the servlet the service adds next to itself. */
  public static final String SERVLET_NAME = "ModuleAServlet";

  private AutoSetup() {}

  /**
   * The classes to create: those of {@link #CLASSES} not present, in that order. None without an alarm service
   * (there is nowhere to put them) or when auto setup is off.
   *
   * @param enabled      the service's autoSetup slot
   * @param alarmService true when the station has an alarm service
   * @param present      the class names found anywhere under the alarm service (null = none)
   */
  public static List<String> classesToCreate(boolean enabled, boolean alarmService, Collection<String> present)
  {
    List<String> out = new ArrayList<String>();
    if (!enabled || !alarmService) return out;
    for (String c : CLASSES)
      if (present == null || !present.contains(c)) out.add(c);
    return out;
  }

  /**
   * Whether to add the dashboard servlet: auto setup on, its type known to the station (the -ux jar installed),
   * no instance found anywhere in the component tree, and the slot name free under the parent.
   */
  public static boolean addServlet(boolean enabled, boolean typeKnown, int instances, boolean nameTaken)
  {
    return enabled && typeKnown && instances == 0 && !nameTaken;
  }

  /**
   * True when {@code root} or a node below it matches. The walk stops at the first match (a station that already
   * has what is looked for is answered after a few nodes, not after the whole tree; children are read in order) and keeps its own stack, so a
   * deep tree cannot overflow the thread's. A null root matches nothing.
   *
   * @param children the nodes directly below a node (null = none)
   */
  public static <T> boolean anyInTree(T root, Function<T, ? extends Iterable<? extends T>> children, Predicate<T> match)
  {
    if (root == null) return false;
    Deque<T> todo = new ArrayDeque<T>();
    todo.push(root);
    while (!todo.isEmpty())
    {
      T node = todo.pop();
      if (match.test(node)) return true;
      Iterable<? extends T> kids = children.apply(node);
      if (kids == null) continue;
      List<T> ordered = new ArrayList<T>();
      for (T kid : kids) ordered.add(kid);
      for (int i = ordered.size() - 1; i >= 0; i--) todo.push(ordered.get(i));   // first child is read first
    }
    return false;
  }

  /**
   * Grid cell index of a component added at the end of a parent that already holds {@code siblings} component
   * children: the next free index, so it never lands on a sibling placed by the same grid.
   */
  public static int appendIndex(int siblings)
  {
    return Math.max(0, siblings);
  }
}
