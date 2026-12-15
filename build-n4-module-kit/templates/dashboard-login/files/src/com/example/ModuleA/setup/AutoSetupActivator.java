/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.setup;

import com.example.ModuleA.BModuleAService;
import com.example.ModuleA.login.model.LoginActivation;
import com.example.ModuleA.setup.model.AutoSetup;
import com.example.ModuleA.setup.model.WsGrid;
import java.util.Arrays;
import java.util.HashSet;
import java.util.List;
import java.util.Set;
import java.util.function.Function;
import java.util.function.Predicate;
import java.util.logging.Logger;
import javax.baja.alarm.BAlarmClass;
import javax.baja.alarm.BAlarmClassFolder;
import javax.baja.alarm.BAlarmRecipient;
import javax.baja.alarm.BAlarmService;
import javax.baja.sys.BComplex;
import javax.baja.sys.BComponent;
import javax.baja.sys.BObject;
import javax.baja.sys.Flags;
import javax.baja.sys.LinkCheck;
import javax.baja.sys.Sys;
import javax.baja.sys.Type;
import javax.baja.util.BTypeSpec;
import javax.baja.util.BWsAnnotation;

/**
 * AutoSetupActivator — the Baja side of {@link AutoSetup}, run once after station start by BModuleAService when its
 * {@code autoSetup} slot is true (the service schedules it with Clock.schedule, so it never runs inside
 * {@code stationStarted()}). Three steps, each guarded on its own (a failure is logged on "ModuleA.setup" and
 * the next step still runs; the station keeps starting), none of them ever changing or removing what exists:
 * <ol>
 *   <li>wire-sheet positions: every component below the service (recursively) that has no {@code wsAnnotation}
 *       gets a grid cell (WsGrid, slot order), added READONLY like Workbench; an existing position is never
 *       moved;</li>
 *   <li>alarm classes: {@link AutoSetup#CLASSES} are added under the AlarmService when no class of that name
 *       exists anywhere below it, each linked (alarm to routeAlarm) to the console recipient found by type when
 *       the AlarmService holds one;</li>
 *   <li>servlet: one ModuleAServlet is added next to the service when a walk of the station's component tree
 *       finds none, the -ux jar is installed (the type is resolved by name: rt cannot import ux) and the slot
 *       name is free.</li>
 * </ol>
 * The caller saves the station when this returns true.
 *
 * <p>This class is compiled only by the module's build (it uses Baja types); it could not be compiled when the
 * template was written. Its decisions are the pure {@link AutoSetup} rules, which have pure tests.</p>
 */
public final class AutoSetupActivator
{
  private static final Logger LOG = Logger.getLogger("ModuleA.setup");
  private static final String WS = "wsAnnotation";
  private static final WsGrid GRID = WsGrid.standard();

  private AutoSetupActivator() {}

  /**
   * Apply the three steps once, after station start (BModuleAService runs it from its scheduled action).
   *
   * @return true when anything was added (the station needs a save)
   */
  public static boolean apply(BModuleAService service)
  {
    if (!service.getAutoSetup()) return false;
    boolean placed = LoginActivation.guarded(LOG, "wire-sheet positions not set", () -> placeTree(service));
    boolean classes = LoginActivation.guarded(LOG, "alarm classes not created", AutoSetupActivator::alarmClasses);
    boolean servlet = LoginActivation.guarded(LOG, "dashboard servlet not added", () -> servlet(service));
    return placed || classes || servlet;
  }

  // ---------------------------------------------------------------- wire sheet

  /** A grid cell, in slot order, for each component below {@code parent} that has none. */
  private static boolean placeTree(BComponent parent)
  {
    boolean changed = false;
    BComponent[] kids = parent.getChildComponents();
    for (int i = 0; i < kids.length; i++)
    {
      changed |= place(kids[i], i);
      changed |= placeTree(kids[i]);
    }
    if (changed && parent instanceof BModuleAService)
      LOG.info("wire-sheet positions set on the components of " + parent.getName() + " that had none");
    return changed;
  }

  /** Add the cell when the component has no position (READONLY, as Workbench adds it); never re-place. */
  private static boolean place(BComponent c, int index)
  {
    if (c.getProperty(WS) != null) return false;
    placeOnWsGrid(c, index);
    return true;
  }

  /**
   * The one place a position is added: grid cell {@code index}, READONLY like Workbench. The name says WsGrid so
   * lint-ws-placement sees at each call that the component is placed.
   */
  private static void placeOnWsGrid(BComponent c, int index)
  {
    c.add(WS, BWsAnnotation.make(GRID.p(index), GRID.q(index), GRID.width()), Flags.READONLY);
  }

  // ---------------------------------------------------------------- alarm classes

  private static boolean alarmClasses()
  {
    BAlarmService alarms = alarmService();
    Set<String> present = new HashSet<String>();
    if (alarms != null) collectClassNames(alarms, present);
    List<String> create = AutoSetup.classesToCreate(true, alarms != null, present);
    if (alarms == null)
    {
      LOG.warning("no AlarmService in the station: the alarm classes " + AutoSetup.CLASSES + " were not created");
      return false;
    }
    boolean changed = false;
    for (String name : create)
    {
      if (alarms.getProperty(name) != null)
      {
        LOG.warning("AlarmService already has a slot named " + name + " that is not an alarm class; create the class by hand");
        continue;
      }
      BAlarmClass ac = new BAlarmClass();
      int index = AutoSetup.appendIndex(alarms.getChildComponents().length);
      placeOnWsGrid(ac, index);
      // slot-store-ok: name comes from AutoSetup.CLASSES, the module's fixed list of alarm class names, never from the station or a field
      alarms.add(name, ac);
      changed = true;
      BAlarmRecipient console = consoleRecipient(alarms);
      LinkCheck check = console == null ? null
        : console.checkLink(ac, BAlarmClass.alarm, BAlarmRecipient.routeAlarm, null);
      if (check != null && !check.isValid())
        LOG.warning("alarm class " + name + " created; console route refused: " + check.getInvalidReason());
      else if (console != null)
      {
        console.linkTo(ac, BAlarmClass.alarm, BAlarmRecipient.routeAlarm);
        LOG.info("alarm class " + name + " created and routed to " + console.getName());
      }
      else LOG.info("alarm class " + name + " created; no console recipient to route it to");
    }
    return changed;
  }

  private static BAlarmService alarmService()
  {
    try
    {
      BComponent c = Sys.getService(BAlarmService.TYPE);
      return c instanceof BAlarmService ? (BAlarmService)c : null;
    }
    catch (Exception e)
    {
      return null;
    }
  }

  /** Every class name under the alarm service and its class folders. */
  private static void collectClassNames(BComponent folder, Set<String> out)
  {
    for (BAlarmClass c : folder.getChildren(BAlarmClass.class)) out.add(c.getName());
    for (BAlarmClassFolder f : folder.getChildren(BAlarmClassFolder.class)) collectClassNames(f, out);
  }

  /** The alarm service's console recipient, found by type name (its class is not API). */
  private static BAlarmRecipient consoleRecipient(BAlarmService alarms)
  {
    for (BAlarmRecipient r : alarms.getChildren(BAlarmRecipient.class))
      if ("ConsoleRecipient".equals(r.getType().getTypeName())) return r;
    return null;
  }

  // ---------------------------------------------------------------- servlet

  private static boolean servlet(BModuleAService service)
  {
    Type type = servletType();
    BComplex parentComplex = service.getParent();
    if (!(parentComplex instanceof BComponent)) return false;
    BComponent parent = (BComponent)parentComplex;
    int instances = type == null ? 0 : (servletExists(type, parent) ? 1 : 0);
    boolean nameTaken = parent.getProperty(AutoSetup.SERVLET_NAME) != null;
    if (!AutoSetup.addServlet(true, type != null, instances, nameTaken))
    {
      if (type == null) LOG.warning("ModuleA-ux is not installed: the dashboard servlet was not added");
      else if (instances == 0 && nameTaken)
        LOG.warning(parent.getName() + " already has a slot named " + AutoSetup.SERVLET_NAME + "; add the servlet by hand");
      return false;
    }
    BObject o = type.getInstance();
    if (!(o instanceof BComponent)) return false;
    BComponent servlet = (BComponent)o;
    int index = AutoSetup.appendIndex(parent.getChildComponents().length);
    placeOnWsGrid(servlet, index);
    parent.add(AutoSetup.SERVLET_NAME, servlet);
    LOG.info("dashboard servlet added under " + parent.getName() + " (/modulea/)");
    return true;
  }

  /** The servlet type, or null when the -ux jar is not installed. */
  private static Type servletType()
  {
    try
    {
      return BTypeSpec.make(AutoSetup.SERVLET_TYPE).getResolvedType();
    }
    catch (Exception e)
    {
      return null;
    }
  }

  /**
   * True when a servlet of {@code type} exists anywhere in the station: a walk of the component tree, never
   * Sys.getServices, which misses a servlet placed inside another component (a station test: one inside the module
   * service was not counted and a second one was added, and the path stayed 404 until a restart). The walk
   * starts below the service's parent, where this module puts it, and stops at the first match
   * ({@link AutoSetup#anyInTree}); only a station with none there is walked from its root, so the usual start
   * (the servlet is already beside the service) reads a few components, not the whole tree.
   */
  private static boolean servletExists(Type type, BComponent parent)
  {
    Predicate<BComponent> isServlet = c -> c.getType().is(type);
    Function<BComponent, List<BComponent>> kids = c -> Arrays.asList(c.getChildComponents());
    if (AutoSetup.anyInTree(parent, kids, isServlet)) return true;
    BComponent root = Sys.getStation();
    return root != null && root != parent && AutoSetup.anyInTree(root, kids, isServlet);
  }
}
