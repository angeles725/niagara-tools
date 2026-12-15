package com.angeles.wsplacement;

import com.example.kitCommon.model.WsGrid;

import java.util.ArrayList;
import java.util.List;

/**
 * Baja-free runner of one relayout (issue #1353): reads the sheet, asks {@link WsRelayout} for the moves, applies each
 * one through {@link Sheet#setAnnotation} and logs what it did. The Baja side is {@link BajaWsSheet}; call
 * {@link #run} from the module type's {@code atSteadyState()} (the station is steady) and after every sync, and from a
 * manual action. Copy it next to {@link WsRelayout} (rename the package).
 *
 * <p>The only write a {@link Sheet} offers is {@code setAnnotation}: a node is never removed, added or renamed to move
 * it, so its handle and every link into and out of it stay. Idempotent: a second run on the sheet it left moves 0.
 *
 * <p>Log lines (one {@link Log#info} each, a {@link Log#warn} for every problem):
 * <pre>
 *   ws-relayout: moved &lt;name&gt; &lt;oldP&gt;,&lt;oldQ&gt; -&gt; &lt;newP&gt;,&lt;newQ&gt;      one per move
 *   ws-relayout: &lt;n&gt; moved, &lt;u&gt; unplaced, &lt;f&gt; failed                        the summary, always last
 *   warn: ws-relayout: no free cell for &lt;name&gt;; it stays where it is
 *   warn: ws-relayout: could not move &lt;name&gt;: &lt;reason&gt;
 * </pre>
 */
public final class WsRelayoutRun
{
  /** Where the lines go (the module's {@code java.util.logging.Logger}, a list in a test). */
  public interface Log
  {
    void info(String line);

    void warn(String line);
  }

  /** The sheet being laid out: every sibling as a {@link WsRelayout.Block}, and the one write the run makes. */
  public interface Sheet
  {
    /** Every child of the sheet's parent: module-created ones ({@code mine}) in their stable order, foreign ones too. */
    List<WsRelayout.Block> blocks();

    /** Set (or, when the node has none yet, add READONLY) the node's {@code wsAnnotation}. Never remove or re-add the node. */
    void setAnnotation(String name, int p, int q, int w) throws Exception;
  }

  /** What one run did: moves made, blocks that fit no free cell, moves that failed. */
  public static final class Result
  {
    public final int moved, unplaced, failed;

    Result(int moved, int unplaced, int failed)
    {
      this.moved = moved;
      this.unplaced = unplaced;
      this.failed = failed;
    }

    public String toString()
    {
      return moved + " moved, " + unplaced + " unplaced, " + failed + " failed";
    }
  }

  private WsRelayoutRun() {}

  /** Plan, apply by {@code setAnnotation} and log. A failing move is a warning; the others still run. */
  public static Result run(Sheet sheet, WsGrid grid, Log log)
  {
    List<WsRelayout.Block> blocks = new ArrayList<WsRelayout.Block>(sheet.blocks());
    WsRelayout.Plan plan = WsRelayout.plan(blocks, grid);
    int moved = 0, failed = 0;
    for (WsRelayout.Move m : plan.moves())
    {
      try
      {
        sheet.setAnnotation(m.name, m.newP, m.newQ, widthOf(blocks, m.name));
        moved++;
        log.info("ws-relayout: moved " + m);
      }
      catch (Exception e)
      {
        failed++;
        log.warn("ws-relayout: could not move " + m.name + ": " + e);
      }
    }
    for (String name : plan.unplaced())
      log.warn("ws-relayout: no free cell for " + name + "; it stays where it is");
    Result result = new Result(moved, plan.unplaced().size(), failed);
    log.info("ws-relayout: " + result);
    return result;
  }

  private static int widthOf(List<WsRelayout.Block> blocks, String name)
  {
    for (WsRelayout.Block b : blocks)
      if (b.name.equals(name)) return b.w;
    throw new IllegalStateException("the plan names a node that is not on the sheet: " + name);
  }
}
