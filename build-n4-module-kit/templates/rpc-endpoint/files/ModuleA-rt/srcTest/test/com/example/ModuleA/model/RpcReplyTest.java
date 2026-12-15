/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.LinkedHashMap;
import java.util.Map;
import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link RpcReply}: the reply is a Map the station turns into JSON, so it holds only JSON-safe values. */
public class RpcReplyTest
{
  @Test
  public void aValueRowCarriesTheNumber()
  {
    Map<String, Object> row = RpcReply.value(21.5);
    assertEquals(Boolean.TRUE, row.get("ok"));
    assertEquals(Double.valueOf(21.5), row.get("value"));
  }

  @Test
  public void aNumberJsonCannotCarryBecomesAnErrorRow()
  {
    for (double bad : new double[] { Double.NaN, Double.POSITIVE_INFINITY, Double.NEGATIVE_INFINITY })
    {
      Map<String, Object> row = RpcReply.value(bad);
      assertEquals(Boolean.FALSE, row.get("ok"));
      assertEquals("bad-value", row.get("error"));
      assertFalse(row.containsKey("value"));
    }
  }

  @Test
  public void anErrorRowCarriesTheCode()
  {
    Map<String, Object> row = RpcReply.error("not-found");
    assertEquals(Boolean.FALSE, row.get("ok"));
    assertEquals("not-found", row.get("error"));
  }

  @Test
  public void aBatchKeepsTheRequestOrderAndCountsItsRows()
  {
    Map<String, Map<String, Object>> rows = new LinkedHashMap<String, Map<String, Object>>();
    rows.put("b", RpcReply.value(1));
    rows.put("a", RpcReply.error("not-found"));
    Map<String, Object> reply = RpcReply.batch(rows);
    assertEquals(Boolean.TRUE, reply.get("ok"));
    assertEquals(Integer.valueOf(2), reply.get("count"));
    @SuppressWarnings("unchecked")
    Map<String, Object> points = (Map<String, Object>) reply.get("points");
    assertEquals("[b, a]", points.keySet().toString());
  }

  @Test
  public void aWriteReplyNamesWhatWasWritten()
  {
    Map<String, Object> reply = RpcReply.written("Plant/Fan1", "setpoint", 21.0);
    assertEquals(Boolean.TRUE, reply.get("ok"));
    assertEquals("Plant/Fan1", reply.get("path"));
    assertEquals("setpoint", reply.get("slot"));
    assertEquals(Double.valueOf(21.0), reply.get("value"));
  }
}
