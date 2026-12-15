package com.angeles.wsplacement;

import com.example.kitCommon.model.WsGrid;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertTrue;

import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

import org.junit.Test;

/**
 * Pure test for {@link WsRelayoutRun} (Baja-free). Run from the kit root:
 *   toolbelt/run-pure-test.sh templates/ws-placement com.angeles.wsplacement.WsRelayoutRunTest
 * The rule: types/logic-authoring.md § Wire-sheet placement, "Relayout of existing nodes" (issue #1353). The fake sheet
 * keeps the links of every node by name and offers the run no way to touch them: the run reaches the sheet only through
 * {@code setAnnotation}, so the links and the order of the nodes are what they were. That a real node keeps its links
 * is checked in a station by BWsRelayoutLinkTest (station-test/).
 */
public class WsRelayoutRunTest
{
  private static final WsGrid GRID = WsGrid.standard();

  /** A sheet in memory: the blocks, the links per node (never changed by a move) and every call made. */
  static final class FakeSheet implements WsRelayoutRun.Sheet
  {
    final List<WsRelayout.Block> blocks;
    final Map<String, List<String>> links = new HashMap<String, List<String>>();
    final List<String> calls = new ArrayList<String>();
    String failOn;

    FakeSheet(WsRelayout.Block... blocks)
    {
      this.blocks = new ArrayList<WsRelayout.Block>(Arrays.asList(blocks));
      for (WsRelayout.Block b : blocks) links.put(b.name, new ArrayList<String>(Arrays.asList("in:" + b.name, "out:" + b.name)));
    }

    public List<WsRelayout.Block> blocks()
    {
      return blocks;
    }

    public void setAnnotation(String name, int p, int q, int w) throws Exception
    {
      calls.add("set " + name + " " + p + "," + q + "," + w);
      if (name.equals(failOn)) throw new Exception("read-only slot");
      for (int i = 0; i < blocks.size(); i++)
      {
        WsRelayout.Block b = blocks.get(i);
        if (b.name.equals(name))
          blocks.set(i, b.mine ? WsRelayout.mine(name, p, q, w, b.h - 3) : WsRelayout.foreign(name, p, q, w, b.h));
      }
    }
  }

  /** The log of a run, in order; warnings carry a "WARN " prefix. */
  static final class Lines implements WsRelayoutRun.Log
  {
    final List<String> lines = new ArrayList<String>();

    public void info(String line)
    {
      lines.add(line);
    }

    public void warn(String line)
    {
      lines.add("WARN " + line);
    }
  }

  private static FakeSheet stacked()
  {
    return new FakeSheet(WsRelayout.mine("a", 6, 6, 8, 2), WsRelayout.mine("b", 10, 10, 8, 2),
      WsRelayout.mine("c", 14, 14, 8, 6), WsRelayout.foreign("user", 3, 3, 8, 4));
  }

  @Test
  public void aRunMovesOnlyBySettingTheAnnotationAndLogsEveryMoveThenTheSummary()
  {
    FakeSheet sheet = stacked();
    Lines log = new Lines();
    WsRelayoutRun.Result r = WsRelayoutRun.run(sheet, GRID, log);
    assertEquals(3, r.moved);
    assertEquals(0, r.unplaced + r.failed);
    assertEquals(3, sheet.calls.size());
    for (String call : sheet.calls) assertTrue(call, call.startsWith("set ") && call.endsWith(",8"));
    assertEquals(4, log.lines.size());
    assertTrue(log.lines.get(0), log.lines.get(0).matches("ws-relayout: moved a 6,6 -> \\d+,\\d+"));
    assertEquals("ws-relayout: 3 moved, 0 unplaced, 0 failed", log.lines.get(3));
    assertFalse(WsRelayout.overlapping(sheet.blocks()));
  }

  @Test
  public void theLinksAndTheOrderOfTheNodesAreTheSameAfterARun()
  {
    FakeSheet sheet = stacked();
    Map<String, List<String>> before = new HashMap<String, List<String>>();
    for (Map.Entry<String, List<String>> e : sheet.links.entrySet()) before.put(e.getKey(), new ArrayList<String>(e.getValue()));
    List<String> names = new ArrayList<String>();
    for (WsRelayout.Block b : sheet.blocks()) names.add(b.name);
    WsRelayoutRun.run(sheet, GRID, new Lines());
    assertEquals(before, sheet.links);
    List<String> after = new ArrayList<String>();
    for (WsRelayout.Block b : sheet.blocks()) after.add(b.name);
    assertEquals(names, after);
  }

  @Test
  public void aSecondRunMovesNothingAndSaysSo()
  {
    FakeSheet sheet = stacked();
    WsRelayoutRun.run(sheet, GRID, new Lines());
    sheet.calls.clear();
    Lines log = new Lines();
    WsRelayoutRun.Result r = WsRelayoutRun.run(sheet, GRID, log);
    assertEquals(0, r.moved);
    assertTrue(sheet.calls.isEmpty());
    assertEquals(Arrays.asList("ws-relayout: 0 moved, 0 unplaced, 0 failed"), log.lines);
  }

  @Test
  public void aMoveThatFailsIsAWarningAndTheOthersStillRun()
  {
    FakeSheet sheet = stacked();
    sheet.failOn = "b";
    Lines log = new Lines();
    WsRelayoutRun.Result r = WsRelayoutRun.run(sheet, GRID, log);
    assertEquals(2, r.moved);
    assertEquals(1, r.failed);
    assertTrue(log.lines.toString(), log.lines.contains("WARN ws-relayout: could not move b: java.lang.Exception: read-only slot"));
    assertEquals("ws-relayout: 2 moved, 0 unplaced, 1 failed", log.lines.get(log.lines.size() - 1));
  }

  @Test
  public void aBlockThatFitsNoFreeCellIsAWarningAndStaysWhereItIs()
  {
    List<WsRelayout.Block> all = new ArrayList<WsRelayout.Block>();
    all.add(WsRelayout.foreign("wall", 0, 0, WsGrid.SHEET_MAX, WsGrid.SHEET_MAX));
    all.add(WsRelayout.mine("a", 6, 6, 8, 2));
    FakeSheet sheet = new FakeSheet(all.toArray(new WsRelayout.Block[0]));
    Lines log = new Lines();
    WsRelayoutRun.Result r = WsRelayoutRun.run(sheet, GRID, log);
    assertEquals(1, r.unplaced);
    assertTrue(sheet.calls.isEmpty());
    assertTrue(log.lines.toString(), log.lines.contains("WARN ws-relayout: no free cell for a; it stays where it is"));
  }
}
