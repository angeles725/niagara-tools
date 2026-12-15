/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.history.model;

import java.util.HashMap;
import java.util.Map;
import java.util.function.Function;
import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link HistoryRequest}; run it with {@code toolbelt/run-pure-test.sh}. */
public class HistoryRequestTest
{
  private static final long NOW = 1_800_000_000_000L;

  private static Function<String, String> params(String... kv)
  {
    Map<String, String> m = new HashMap<>();
    for (int i = 0; i < kv.length; i += 2) m.put(kv[i], kv[i + 1]);
    return m::get;
  }

  private static HistoryRequest ok(String... kv)
  {
    HistoryRequest.Parsed p = HistoryRequest.parse(params(kv), NOW);
    assertNull(p.error);
    return p.request;
  }

  private static String error(String... kv)
  {
    HistoryRequest.Parsed p = HistoryRequest.parse(params(kv), NOW);
    assertNull(p.request);
    return p.error;
  }

  @Test
  public void aMissingRangeIsTheDefaultWindowEndingNow()
  {
    HistoryRequest r = ok("id", "/Station/Temp1");
    assertEquals("/Station/Temp1", r.id());
    assertEquals("24h", r.range());
    assertEquals(NOW, r.toMillis());
    assertEquals(NOW - 86_400_000L, r.fromMillis());
    assertEquals(86_400_000L, r.spanMillis());
  }

  @Test
  public void everyAllowedRangeIsItsLength()
  {
    assertEquals(3_600_000L, ok("id", "/S/h", "range", "1h").spanMillis());
    assertEquals(21_600_000L, ok("id", "/S/h", "range", "6h").spanMillis());
    assertEquals(604_800_000L, ok("id", "/S/h", "range", "7d").spanMillis());
    assertEquals(2_592_000_000L, ok("id", "/S/h", "range", "30d").spanMillis());
  }

  @Test
  public void aRangeOutsideTheAllowListIsRefusedBeforeAnyQuery()
  {
    String text = "range must be one of 1h, 6h, 24h, 7d, 30d";
    assertEquals(text, error("id", "/S/h", "range", "1y"));
    assertEquals(text, error("id", "/S/h", "range", "24H"));
    assertEquals(text, error("id", "/S/h", "range", " 6h"));
    assertEquals(text, error("id", "/S/h", "range", ""));
    assertEquals(text, HistoryRequest.badRangeText());
  }

  @Test
  public void theIdMustLookLikeAHistoryId()
  {
    assertEquals("/Station/Temp1", ok("id", "/Station/Temp1").id());
    assertEquals("/Station/Temp$201", ok("id", "/Station/Temp$201").id());
    assertEquals("/a.b-c/d_e", ok("id", "/a.b-c/d_e").id());
    String text = "id must look like /station/history";
    for (String bad : new String[] { null, "", "Temp1", "/a", "/a/", "//b", "/a/b/c", "/a/b c", "/a/b'", "/a/b|bql:x",
        "/a/b\n", "/a/../b", "history:/a/b", "^a/b" })
      assertEquals("id " + bad, text, error("id", bad));
  }

  @Test
  public void anIdIsNeverTrimmed()
  {
    assertEquals("id must look like /station/history", error("id", " /S/h"));
  }

  @Test
  public void theBudgetDefaultsAndIsClampedByTheServer()
  {
    assertEquals(1000, ok("id", "/S/h").maxPoints());
    assertEquals(300, ok("id", "/S/h", "max", "300").maxPoints());
    assertEquals(5000, ok("id", "/S/h", "max", "999999").maxPoints());
    assertEquals(2, ok("id", "/S/h", "max", "0").maxPoints());
    assertEquals(2, ok("id", "/S/h", "max", "-7").maxPoints());
  }

  @Test
  public void aBudgetThatIsNotANumberIsRefused()
  {
    String text = "max must be a whole number";
    assertEquals(text, error("id", "/S/h", "max", "many"));
    assertEquals(text, error("id", "/S/h", "max", "1.5"));
    assertEquals(text, error("id", "/S/h", "max", ""));
    assertEquals(text, error("id", "/S/h", "max", "99999999999999999999"));
  }

  @Test
  public void theFirstFaultWinsInTheOrderIdRangeMax()
  {
    assertEquals("id must look like /station/history", error("id", "x", "range", "q", "max", "q"));
    assertEquals(HistoryRequest.badRangeText(), error("id", "/S/h", "range", "q", "max", "q"));
  }
}
