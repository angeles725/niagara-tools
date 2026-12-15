package com.angeles.wsplacement;

import com.example.kitCommon.model.WsGrid;

import java.util.ArrayList;
import java.util.List;
import java.util.function.Predicate;
import java.util.logging.Level;
import java.util.logging.Logger;

import javax.baja.sys.BComponent;
import javax.baja.sys.Flags;
import javax.baja.sys.Property;
import javax.baja.util.BWsAnnotation;

/**
 * The Baja side of {@link WsRelayoutRun} (issue #1353): the children of one parent component as
 * {@link WsRelayout.Block}s, and the one write a relayout makes, the {@code wsAnnotation} of a child. The rest of the
 * relayout is Baja-free and pure-tested ({@link WsRelayout}, {@link WsRelayoutRun}).
 *
 * <p>Call it from the type that owns the sheet, once the station is steady and after every sync:
 * <pre>
 *   public void atSteadyState() throws Exception { BajaWsSheet.relayout(this, c -&gt; c instanceof BMyBlock, WsGrid.forSummaryCount(n)); }
 * </pre>
 * {@code mine} says which children the module created; every other child only occupies space and is never moved.
 *
 * <p>Sizes: a child's height is {@code 2 + its SUMMARY slots + 1} wixels (B1194 §1194.8), its width and position come
 * from its {@code wsAnnotation}. A child with no annotation yet sits where Workbench's stagger shows it (child k at
 * {@code 2 + 4k}, width 8), so the planner moves it and {@link #setAnnotation} adds the slot READONLY, as the add-if-absent rule does.
 * Nothing here removes, re-adds or renames a node. Needs {@code baja.jar} on the compile path.
 */
public final class BajaWsSheet implements WsRelayoutRun.Sheet
{
  private static final Logger LOG = Logger.getLogger("ws-relayout");
  private final BComponent parent;
  private final Predicate<BComponent> mine;

  public BajaWsSheet(BComponent parent, Predicate<BComponent> mine)
  {
    this.parent = parent;
    this.mine = mine;
  }

  /** One run on {@code parent}: plan, set the annotations that must move, log to the "ws-relayout" logger. */
  public static WsRelayoutRun.Result relayout(BComponent parent, Predicate<BComponent> mine, WsGrid grid)
  {
    return WsRelayoutRun.run(new BajaWsSheet(parent, mine), grid, new WsRelayoutRun.Log()
    {
      public void info(String line)
      {
        LOG.info(line);
      }

      public void warn(String line)
      {
        LOG.log(Level.WARNING, line);
      }
    });
  }

  public List<WsRelayout.Block> blocks()
  {
    List<WsRelayout.Block> out = new ArrayList<WsRelayout.Block>();
    int k = 0;
    for (BComponent c : parent.getChildComponents())
    {
      Property slot = c.getProperty(BWsAnnotation.PROPERTY_NAME);
      BWsAnnotation a = slot != null && c.get(slot) instanceof BWsAnnotation ? (BWsAnnotation)c.get(slot) : null;
      int p = a != null ? a.p : 2 + 4 * k, q = a != null ? a.q : 2 + 4 * k, w = a != null ? a.wixelWidth : WsGrid.GLYPH_WIDTH;
      int summary = summarySlots(c);
      out.add(mine.test(c) ? WsRelayout.mine(c.getName(), p, q, w, summary) : WsRelayout.foreign(c.getName(), p, q, w, 2 + summary + 1));
      k++;
    }
    return out;
  }

  public void setAnnotation(String name, int p, int q, int w)
  {
    BComponent c = (BComponent)parent.get(name);
    BWsAnnotation a = BWsAnnotation.make(p, q, w);
    if (c.getProperty(BWsAnnotation.PROPERTY_NAME) == null) c.add(BWsAnnotation.PROPERTY_NAME, a, Flags.READONLY);
    else c.set(BWsAnnotation.PROPERTY_NAME, a);
  }

  private static int summarySlots(BComponent c)
  {
    int n = 0;
    for (Property p : c.getPropertiesArray())
      if (Flags.isSummary(c, p)) n++;
    return n;
  }
}
