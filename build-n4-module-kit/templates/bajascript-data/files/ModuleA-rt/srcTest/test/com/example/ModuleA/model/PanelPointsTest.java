/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.Arrays;
import java.util.Map;
import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link PanelPoints}; run it with {@code toolbelt/run-pure-test.sh}. */
public class PanelPointsTest
{
  @Test
  public void theBoundsArePinned()
  {
    // watchShape.js caps the list it takes at the same MAX_POINTS (its node test pins 50 too): change both together
    assertEquals(50, PanelPoints.MAX_POINTS);
    assertEquals(300, PanelPoints.MAX_ORD_LENGTH);
  }

  @Test
  public void linesAndCommasAreTrimmedAndEmptyEntriesDropped()
  {
    PanelPoints.Parsed p = PanelPoints.parse(" station:|slot:/Plant/Fan1 ,\nstation:|slot:/Plant/Fan2\r\n\n,");
    assertEquals(Arrays.asList("station:|slot:/Plant/Fan1", "station:|slot:/Plant/Fan2"), p.ords);
    assertEquals(0, p.rejected);
  }

  @Test
  public void aNullOrBlankSlotIsAnEmptyListNotAFault()
  {
    for (String s : new String[] { null, "", "  \n , " })
    {
      PanelPoints.Parsed p = PanelPoints.parse(s);
      assertTrue(p.ords.isEmpty());
      assertEquals(0, p.rejected);
    }
  }

  @Test
  public void aDuplicateIsListedOnce()
  {
    assertEquals(1, PanelPoints.parse("station:|slot:/a,station:|slot:/a").ords.size());
  }

  @Test
  public void onlyASlotOrdOfTheStationPasses()
  {
    for (String bad : new String[] { "slot:/a", "station:|slot:/a|bql:select *", "station:|slot:/a|view:x", "station:|file:^x", "station:|slot:/",
                                     "http://x/y", "station:|slot:/a/../b", "station:|slot:/a b", "station:|slot:a", "local:|fox:|station:|slot:/a" })
    {
      PanelPoints.Parsed p = PanelPoints.parse(bad);
      assertTrue("kept " + bad, p.ords.isEmpty());
      assertEquals("not counted: " + bad, 1, p.rejected);
    }
  }

  @Test
  public void aLongOrdIsRejectedAtTheEdge()
  {
    StringBuilder s = new StringBuilder("station:|slot:/");
    while (s.length() < PanelPoints.MAX_ORD_LENGTH) s.append('a');
    assertEquals(1, PanelPoints.parse(s.toString()).ords.size());
    assertEquals(1, PanelPoints.parse(s.append('a').toString()).rejected);
  }

  @Test
  public void theListIsCappedAndTheOverflowIsCounted()
  {
    StringBuilder s = new StringBuilder();
    for (int i = 0; i < PanelPoints.MAX_POINTS + 3; i++) s.append("station:|slot:/p").append(i).append('\n');
    PanelPoints.Parsed p = PanelPoints.parse(s.toString());
    assertEquals(PanelPoints.MAX_POINTS, p.ords.size());
    assertEquals(3, p.rejected);
    assertEquals("station:|slot:/p0", p.ords.get(0));
  }

  @Test
  public void theReplyIsAJsonSafeMapWithTheOrdsInOrder()
  {
    Map<String, Object> reply = PanelPoints.reply(PanelPoints.parse("station:|slot:/b\nstation:|slot:/a\nbad"));
    assertEquals(Boolean.TRUE, reply.get("ok"));
    assertEquals(Integer.valueOf(2), reply.get("count"));
    assertEquals(Integer.valueOf(1), reply.get("rejected"));
    assertEquals(Arrays.asList("station:|slot:/b", "station:|slot:/a"), reply.get("ords"));
  }
}
