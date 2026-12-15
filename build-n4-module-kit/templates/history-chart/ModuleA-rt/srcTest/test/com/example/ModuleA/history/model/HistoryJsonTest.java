/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.history.model;

import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link HistoryJson}. */
public class HistoryJsonTest
{
  @Test
  public void aSeriesIsOneObjectWithParallelArrays()
  {
    SeriesBuilder b = new SeriesBuilder(RollupPlan.choose(1000L, 1, 1000), 1000, 10);
    b.add(1000L, 1.5);
    b.add(2000L, -2.0);
    String json = HistoryJson.series("/S/h", "1h", 0L, 3600000L, b.finish());
    assertEquals("{\"id\":\"/S/h\",\"range\":\"1h\",\"from\":0,\"to\":3600000,\"rollupMs\":0,\"records\":2,"
        + "\"skipped\":0,\"truncated\":false,\"t\":[1000,2000],\"v\":[1.5,-2.0]}", json);
  }

  @Test
  public void anEmptySeriesHasEmptyArrays()
  {
    SeriesBuilder b = new SeriesBuilder(RollupPlan.choose(1L, 0, 10), 10, 10);
    String json = HistoryJson.series("/S/h", "1h", 0L, 1L, b.finish());
    assertTrue(json, json.endsWith("\"t\":[],\"v\":[]}"));
  }

  @Test
  public void anErrorIsOneObjectWithTheTextEscaped()
  {
    assertEquals("{\"error\":\"no such history\"}", HistoryJson.error("no such history"));
    assertEquals("{\"error\":\"a\\\"b\\\\c\\n\\u0001\"}", HistoryJson.error("a\"b\\c\n\u0001"));
  }

  @Test
  public void anIdThatNeedsEscapingIsEscaped()
  {
    SeriesBuilder b = new SeriesBuilder(RollupPlan.choose(1L, 0, 10), 10, 10);
    assertTrue(HistoryJson.series("/S/a\"b", "1h", 0L, 1L, b.finish()).startsWith("{\"id\":\"/S/a\\\"b\""));
  }
}
