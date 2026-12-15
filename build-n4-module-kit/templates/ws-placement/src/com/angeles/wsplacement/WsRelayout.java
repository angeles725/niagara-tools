package com.angeles.wsplacement;

import com.example.kitCommon.model.WsGrid;

import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

/**
 * Baja-free relayout planner for the children a module created on a wire sheet (issue #1353): which module-created
 * block moves, and to which cell, so that no two glyphs overlap, without touching the layout the user made. Copy it next to
 * {@link WsGrid} (rename the package) and test it with the module's pure tests; it needs no Niagara class.
 *
 * <p>The rules it implements (types/logic-authoring.md § Wire-sheet placement, "Relayout of existing nodes"):
 * <ol>
 * <li><b>Real size:</b> a block is {@code w} wide (from its annotation) and {@code 2 + SUMMARY slots + 1} tall
 *     ({@link #mine}); a foreign node's height is the one the caller reads from it ({@link #foreign}).</li>
 * <li><b>Occupancy of ALL siblings:</b> module-created and foreign blocks are rectangles; two blocks collide when they
 *     overlap or come closer than {@link #MARGIN} wixel. A foreign block is never moved, it only occupies space.</li>
 * <li><b>Every module-created block is reviewed</b>, also those of older syncs and older grids; each moved block goes
 *     to the first free cell of the one grid, in the stable order the caller gave.</li>
 * <li><b>The user's layout stays:</b> a module block that collides with nothing and is not on Workbench's default
 *     diagonal stack ({@link #onDefaultStagger}) is not moved, whatever grid it sits on.</li>
 * <li><b>The result is a list of moves, never an add or a remove:</b> apply each as
 *     {@code set("wsAnnotation", BWsAnnotation.make(p, q, w))} (the flags stay), so the component, its handle and every
 *     link into and out of it survive.</li>
 * <li><b>Idempotent:</b> {@link #apply} of a plan, planned again, gives no move.</li>
 * </ol>
 * A block that fits no free cell is listed in {@link Plan#unplaced()} and stays where it is: log it as a warning.
 */
public final class WsRelayout
{
  /** Wixels of free space two blocks keep between them. */
  public static final int MARGIN = 1;

  /** One block on the sheet: its annotation (p, q, w) and its height. */
  public static final class Block
  {
    public final String name;
    public final int p, q, w, h;
    /** True for a node the module created (it may move); false for a node it did not (it only occupies space). */
    public final boolean mine;

    Block(String name, int p, int q, int w, int h, boolean mine)
    {
      this.name = name;
      this.p = p;
      this.q = q;
      this.w = w;
      this.h = h;
      this.mine = mine;
    }

    Block at(int newP, int newQ)
    {
      return new Block(name, newP, newQ, w, h, mine);
    }
  }

  /** A module-created block with {@code summaryCount} SUMMARY slot bars: {@code 2 + n + 1} wixels tall (B1194 §1194.8). */
  public static Block mine(String name, int p, int q, int w, int summaryCount)
  {
    if (summaryCount < 0) throw new IllegalArgumentException("summaryCount < 0: " + summaryCount);
    return new Block(name, p, q, w, 2 + summaryCount + 1, true);
  }

  /** A node the module did not create, with the height read from it; it is never moved. */
  public static Block foreign(String name, int p, int q, int w, int h)
  {
    return new Block(name, p, q, w, h, false);
  }

  /** One move: the new annotation cell of an existing node. */
  public static final class Move
  {
    public final String name;
    public final int oldP, oldQ, newP, newQ;

    Move(String name, int oldP, int oldQ, int newP, int newQ)
    {
      this.name = name;
      this.oldP = oldP;
      this.oldQ = oldQ;
      this.newP = newP;
      this.newQ = newQ;
    }

    /** The line to log for this move: node, old cell, new cell. */
    public String toString()
    {
      return name + " " + oldP + "," + oldQ + " -> " + newP + "," + newQ;
    }
  }

  /** What a relayout does: the moves, in the order of the blocks, and the names that fit no free cell. */
  public static final class Plan
  {
    private final List<Move> moves = new ArrayList<Move>();
    private final List<String> unplaced = new ArrayList<String>();

    public List<Move> moves()
    {
      return Collections.unmodifiableList(moves);
    }

    public List<String> unplaced()
    {
      return Collections.unmodifiableList(unplaced);
    }
  }

  /** True when the block sits where Workbench's auto stagger puts a new node: p == q, 2 + 4k, width 8 (WsController.java:398-405). */
  public static boolean onDefaultStagger(Block b)
  {
    return b.p == b.q && b.p >= 2 && (b.p - 2) % 4 == 0 && b.w == 8;
  }

  /** True when the two blocks overlap or are closer than {@link #MARGIN}. */
  public static boolean collide(Block a, Block b)
  {
    return a.p < b.p + b.w + MARGIN && b.p < a.p + a.w + MARGIN && a.q < b.q + b.h + MARGIN && b.q < a.q + a.h + MARGIN;
  }

  /** True when two blocks overlap and at least one is module-created (two foreign nodes are not the module's to fix). */
  public static boolean overlapping(List<Block> blocks)
  {
    for (int i = 0; i < blocks.size(); i++)
      for (int j = i + 1; j < blocks.size(); j++)
      {
        Block a = blocks.get(i), b = blocks.get(j);
        if ((a.mine || b.mine) && a.p < b.p + b.w && b.p < a.p + a.w && a.q < b.q + b.h && b.q < a.q + a.h) return true;
      }
    return false;
  }

  /** The plan for {@code blocks} (the module blocks in their stable order) on {@code grid}: see the class comment. */
  public static Plan plan(List<Block> blocks, WsGrid grid)
  {
    Plan plan = new Plan();
    List<Block> placed = new ArrayList<Block>();    // foreign blocks and the module blocks that stay
    List<Block> pending = new ArrayList<Block>();   // module blocks that collide or sit on the default stagger
    for (Block b : blocks)
      if (!b.mine) placed.add(b);
    for (Block b : blocks)
      if (b.mine)
      {
        if (!onDefaultStagger(b) && !collidesAny(b, placed)) placed.add(b);
        else pending.add(b);
      }
    for (Block b : pending)
    {
      Block spot = firstFreeCell(b, placed, grid);
      if (spot == null)
      {
        plan.unplaced.add(b.name);
        placed.add(b);
        continue;
      }
      placed.add(spot);
      plan.moves.add(new Move(b.name, b.p, b.q, spot.p, spot.q));
    }
    return plan;
  }

  /** The blocks after the plan: same nodes, same order, the moved ones at their new cell. */
  public static List<Block> apply(List<Block> blocks, Plan plan)
  {
    List<Block> out = new ArrayList<Block>();
    for (Block b : blocks)
    {
      Block moved = b;
      for (Move m : plan.moves)
        if (m.name.equals(b.name)) moved = b.at(m.newP, m.newQ);
      out.add(moved);
    }
    return out;
  }

  private static boolean collidesAny(Block b, List<Block> others)
  {
    for (Block o : others)
      if (collide(b, o)) return true;
    return false;
  }

  /**
   * The block at the first cell of the grid that fits the sheet and collides with nothing placed, or null. The
   * search ends at the grid's own cell count ({@link WsGrid#cells()}), not at a fixed large number: past it no cell fits.
   */
  private static Block firstFreeCell(Block b, List<Block> placed, WsGrid grid)
  {
    for (int i = 0, n = grid.cells(); i < n; i++)
    {
      if (!grid.fits(i)) continue;
      Block at = b.at(grid.p(i), grid.q(i));
      if (at.p + at.w <= WsGrid.SHEET_MAX && at.q + at.h <= WsGrid.SHEET_MAX && !collidesAny(at, placed)) return at;
    }
    return null;
  }
}
