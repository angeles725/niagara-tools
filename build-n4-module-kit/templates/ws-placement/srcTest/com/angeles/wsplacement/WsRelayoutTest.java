package com.angeles.wsplacement;

import com.example.kitCommon.model.WsGrid;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertTrue;

import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Random;
import java.util.Set;

import org.junit.Test;

/**
 * Pure test for {@link WsRelayout} (Baja-free). Run from the kit root:
 *   toolbelt/run-pure-test.sh templates/ws-placement com.angeles.wsplacement.WsRelayoutTest
 * The rule: types/logic-authoring.md § Wire-sheet placement, "Relayout of existing nodes" (issue #1353). A move is a
 * {@code set("wsAnnotation", ...)}, so the component, its handle and every link stay: the planner only ever returns a
 * new cell for a name it was given, never an add or a remove (movesAreOnlyNewCellsOfGivenNames). Whether the links of a
 * real node survive is the live recipe's check, not a pure test's.
 */
public class WsRelayoutTest
{
  private static final WsGrid GRID = WsGrid.standard();

  @Test
  public void stackedDiagonalModuleNodesMoveToCellsThatDoNotOverlap()
  {
    // Workbench's default stagger: (6,6), (10,10), (14,14), width 8 -> three glyphs on top of each other.
    List<WsRelayout.Block> blocks = list(
      WsRelayout.mine("a", 6, 6, 8, 2), WsRelayout.mine("b", 10, 10, 8, 2), WsRelayout.mine("c", 14, 14, 8, 2));
    assertTrue(WsRelayout.overlapping(blocks));
    WsRelayout.Plan plan = WsRelayout.plan(blocks, GRID);
    assertEquals(3, plan.moves().size());
    assertTrue(plan.unplaced().isEmpty());
    assertFalse(WsRelayout.overlapping(WsRelayout.apply(blocks, plan)));
  }

  @Test
  public void aTallGlyphNeverRunsIntoTheBlockBelowIt()
  {
    // 22 SUMMARY slots = 25 wixels tall; the standard grid's 10-wixel rows would put the next row inside it.
    List<WsRelayout.Block> blocks = list(
      WsRelayout.mine("tall", 3, 3, 8, 22), WsRelayout.mine("next", 3, 13, 8, 2), WsRelayout.mine("small", 17, 3, 8, 0));
    assertTrue(WsRelayout.overlapping(blocks));
    List<WsRelayout.Block> after = WsRelayout.apply(blocks, WsRelayout.plan(blocks, GRID));
    assertFalse(WsRelayout.overlapping(after));
    assertEquals(25, WsRelayout.mine("t", 0, 0, 8, 22).h);   // 2 + 22 + 1
  }

  @Test
  public void aMixedOldAndNewGridIsResolvedByTheCollisionsOnly()
  {
    // The old grid spaced rows 6 apart (cells at q = 3, 9, 15); the new one spaces them 28 apart for 22-slot glyphs.
    List<WsRelayout.Block> blocks = list(
      WsRelayout.mine("old0", 3, 3, 8, 22), WsRelayout.mine("old1", 3, 9, 8, 22),   // old grid, overlapping
      WsRelayout.mine("new0", 17, 3, 8, 22), WsRelayout.mine("new1", 17, 31, 8, 22)); // new grid, clean
    WsGrid tall = WsGrid.forSummaryCount(22);
    WsRelayout.Plan plan = WsRelayout.plan(blocks, tall);
    assertEquals(1, plan.moves().size());
    assertEquals("old1", plan.moves().get(0).name);
    assertFalse(WsRelayout.overlapping(WsRelayout.apply(blocks, plan)));
  }

  @Test
  public void foreignNodesAreNeverMovedAndCountAsOccupiedSpace()
  {
    // Cell 0 and cell 1 of the grid hold nodes the module did not create.
    List<WsRelayout.Block> blocks = list(
      WsRelayout.foreign("userA", GRID.p(0), GRID.q(0), 8, 5), WsRelayout.foreign("userB", GRID.p(1), GRID.q(1), 8, 5),
      WsRelayout.mine("a", 6, 6, 8, 2));
    WsRelayout.Plan plan = WsRelayout.plan(blocks, GRID);
    assertEquals(1, plan.moves().size());
    WsRelayout.Move m = plan.moves().get(0);
    assertEquals("a", m.name);
    assertFalse(m.newP == GRID.p(0) && m.newQ == GRID.q(0));
    assertFalse(m.newP == GRID.p(1) && m.newQ == GRID.q(1));
    assertFalse(WsRelayout.overlapping(WsRelayout.apply(blocks, plan)));
  }

  @Test
  public void aHandPlacedBlockThatCollidesWithNothingStaysWhereTheUserPutIt()
  {
    List<WsRelayout.Block> blocks = list(
      WsRelayout.mine("userMoved", 200, 150, 8, 3),      // off the grid, off the diagonal, alone
      WsRelayout.mine("oldGrid", 3, 9, 8, 2),            // an old-grid cell, alone
      WsRelayout.mine("stacked", 6, 6, 8, 2));           // on the default diagonal
    WsRelayout.Plan plan = WsRelayout.plan(blocks, GRID);
    assertEquals(1, plan.moves().size());
    assertEquals("stacked", plan.moves().get(0).name);
  }

  @Test
  public void aSecondRunMovesNothing()
  {
    List<WsRelayout.Block> blocks = list(
      WsRelayout.mine("a", 6, 6, 8, 2), WsRelayout.mine("b", 6, 6, 8, 2), WsRelayout.mine("c", 10, 10, 8, 22),
      WsRelayout.mine("d", 3, 3, 8, 4), WsRelayout.foreign("u", 20, 20, 8, 6));
    List<WsRelayout.Block> once = WsRelayout.apply(blocks, WsRelayout.plan(blocks, GRID));
    assertTrue(WsRelayout.plan(once, GRID).moves().isEmpty());
  }

  @Test
  public void movesAreOnlyNewCellsOfGivenNames()
  {
    List<WsRelayout.Block> blocks = list(
      WsRelayout.mine("a", 6, 6, 8, 2), WsRelayout.mine("b", 6, 6, 8, 2), WsRelayout.foreign("u", 20, 20, 8, 6));
    WsRelayout.Plan plan = WsRelayout.plan(blocks, GRID);
    Set<String> names = new HashSet<String>();
    for (WsRelayout.Block b : blocks) names.add(b.name);
    Set<String> moved = new HashSet<String>();
    for (WsRelayout.Move m : plan.moves())
    {
      assertTrue("a move names a node it was given: " + m.name, names.contains(m.name));
      assertTrue("a node moves once: " + m.name, moved.add(m.name));
      assertFalse("a move changes the cell", m.oldP == m.newP && m.oldQ == m.newQ);
    }
    List<WsRelayout.Block> after = WsRelayout.apply(blocks, plan);
    assertEquals(blocks.size(), after.size());
    for (int i = 0; i < blocks.size(); i++)
    {
      assertEquals(blocks.get(i).name, after.get(i).name);   // same nodes, same order: nothing removed, nothing re-added
      assertEquals(blocks.get(i).w, after.get(i).w);
      assertEquals(blocks.get(i).h, after.get(i).h);
    }
  }

  @Test
  public void aBlockThatFitsNowhereIsReportedAndLeftWhereItIs()
  {
    // A sheet-high foreign node leaves no free cell for a 22-slot glyph on a 600 x 600 sheet.
    List<WsRelayout.Block> blocks = list(
      WsRelayout.foreign("wall", 0, 0, 600, 600), WsRelayout.mine("a", 6, 6, 8, 22));
    WsRelayout.Plan plan = WsRelayout.plan(blocks, GRID);
    assertTrue(plan.moves().isEmpty());
    assertEquals(1, plan.unplaced().size());
    assertEquals("a", plan.unplaced().get(0));

    // The search ends at the grid's own cell count (WsGrid.cells()), not at a fixed large number: every cell of the
    // grid is still reachable (cells() stacked blocks all find one), and the one block more is reported, not lost.
    int cells = GRID.cells();
    List<WsRelayout.Block> stacked = new ArrayList<WsRelayout.Block>();
    for (int i = 0; i <= cells; i++) stacked.add(WsRelayout.mine("s" + i, 2, 2, 8, 0));
    WsRelayout.Plan full = WsRelayout.plan(stacked, GRID);
    assertEquals(cells, full.moves().size());
    assertEquals(1, full.unplaced().size());
    assertEquals("s" + cells, full.unplaced().get(0));
  }

  @Test
  public void noTwoModuleOrForeignRectanglesOverlapAfterRelayoutOfRandomSheets()
  {
    Random rnd = new Random(1353);
    for (int round = 0; round < 200; round++)
    {
      List<WsRelayout.Block> blocks = new ArrayList<WsRelayout.Block>();
      int n = 5 + rnd.nextInt(40);
      for (int i = 0; i < n; i++)
      {
        int p = rnd.nextInt(120), q = rnd.nextInt(120), summary = rnd.nextInt(3) == 0 ? rnd.nextInt(26) : rnd.nextInt(5);
        blocks.add(i % 7 == 0 ? WsRelayout.foreign("f" + i, p, q, 8, 3 + summary) : WsRelayout.mine("m" + i, p, q, 8, summary));
      }
      WsRelayout.Plan plan = WsRelayout.plan(blocks, WsGrid.forSummaryCount(25));
      List<WsRelayout.Block> after = WsRelayout.apply(blocks, plan);
      assertTrue("round " + round, plan.unplaced().isEmpty());
      assertFalse("round " + round, WsRelayout.overlapping(after));
      assertTrue("round " + round + ": a second run moves 0", WsRelayout.plan(after, WsGrid.forSummaryCount(25)).moves().isEmpty());
      for (WsRelayout.Block b : after)
        if (b.mine) assertTrue("inside the sheet: " + b.name, b.p >= 0 && b.q >= 0 && b.p + b.w <= 600 && b.q + b.h <= 600);
    }
  }

  private static List<WsRelayout.Block> list(WsRelayout.Block... blocks)
  {
    List<WsRelayout.Block> out = new ArrayList<WsRelayout.Block>();
    for (WsRelayout.Block b : blocks) out.add(b);
    return out;
  }
}
