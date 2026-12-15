/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link RpcPayload}; run it with {@code toolbelt/run-pure-test.sh}. */
public class RpcPayloadTest
{
  private static void rejected(Object raw)
  {
    try
    {
      RpcPayload.paths(raw);
      fail("accepted: " + raw);
    }
    catch (IllegalArgumentException expected)
    {
      assertNotNull(expected.getMessage());
    }
  }

  @Test
  public void theBoundsArePinned()
  {
    // rpcShape.js chunks at the same MAX_PATHS (its node test pins 50 too): change both together
    assertEquals(50, RpcPayload.MAX_PATHS);
    assertEquals(200, RpcPayload.MAX_PATH_LENGTH);
  }

  @Test
  public void aListOfRelativePathsPasses()
  {
    assertEquals(Arrays.asList("Plant/Fan1", "a.b/c_d$20e"), RpcPayload.paths(Arrays.asList("Plant/Fan1", "a.b/c_d$20e")));
  }

  @Test
  public void theBoundOnTheCountHoldsAtTheEdge()
  {
    List<String> max = new ArrayList<String>();
    for (int i = 0; i < RpcPayload.MAX_PATHS; i++) max.add("p" + i);
    assertEquals(RpcPayload.MAX_PATHS, RpcPayload.paths(max).size());
    max.add("one-too-many");
    rejected(max);
  }

  @Test
  public void notAListOrAnEmptyListIsRefused()
  {
    rejected(null);
    rejected("Plant/Fan1");
    rejected(new HashMap<String, Object>());
    rejected(new ArrayList<String>());
  }

  @Test
  public void aPathThatEscapesTheScopeIsRefused()
  {
    for (String bad : new String[] { "", "/Plant", "Plant/../Admin", "..", ".", "a//b", "a/", "slot:/Plant", "a|b", "a b", "a\nb",
                                     "station:|slot:/x" })
      rejected(Arrays.asList(bad));
    rejected(Arrays.asList("ok", 5));
    rejected(Arrays.asList((Object) null));
  }

  @Test
  public void aLongPathIsRefusedAtTheEdge()
  {
    StringBuilder s = new StringBuilder();
    for (int i = 0; i < RpcPayload.MAX_PATH_LENGTH; i++) s.append('a');
    assertEquals(1, RpcPayload.paths(Arrays.asList(s.toString())).size());
    rejected(Arrays.asList(s.append('a').toString()));
  }

  private static Map<String, Object> request(Object path, Object slot, Object value)
  {
    Map<String, Object> m = new HashMap<String, Object>();
    m.put("path", path);
    m.put("slot", slot);
    m.put("value", value);
    return m;
  }

  @Test
  public void aWriteRequestIsParsedAndBounded()
  {
    RpcPayload.WriteRequest w = RpcPayload.write(request("Plant/Fan1", "setpoint", Integer.valueOf(21)));
    assertEquals("Plant/Fan1", w.path);
    assertEquals("setpoint", w.slot);
    assertEquals(21.0, w.value, 0.0);
    assertEquals(-RpcPayload.MAX_ABS_VALUE, RpcPayload.write(request("a", "s", Double.valueOf(-RpcPayload.MAX_ABS_VALUE))).value, 0.0);
  }

  @Test
  public void aBadWriteRequestIsRefused()
  {
    Object[][] bad = {
      { "a", "s", Double.valueOf(RpcPayload.MAX_ABS_VALUE * 2) }, { "a", "s", Double.valueOf(Double.NaN) },
      { "a", "s", Double.valueOf(Double.POSITIVE_INFINITY) }, { "a", "s", "21" }, { "a", "s", null },
      { "a", "1bad", Integer.valueOf(1) }, { "a", "has space", Integer.valueOf(1) }, { "a", "", Integer.valueOf(1) },
      { "../a", "s", Integer.valueOf(1) }, { null, "s", Integer.valueOf(1) }, { "a", null, Integer.valueOf(1) },
    };
    for (Object[] b : bad)
      try
      {
        RpcPayload.write(request(b[0], b[1], b[2]));
        fail("accepted " + Arrays.toString(b));
      }
      catch (IllegalArgumentException expected)
      {
        assertNotNull(expected.getMessage());
      }
    try
    {
      RpcPayload.write("not a map");
      fail("accepted a string");
    }
    catch (IllegalArgumentException expected)
    {
      assertNotNull(expected.getMessage());
    }
  }

  @Test
  public void theOrdIsTheScopePlusThePathAndNothingElse()
  {
    assertEquals("station:|slot:/Plant/Fan1", RpcPayload.ord("station:|slot:/Plant/", "Fan1"));
    assertEquals("station:|slot:/Plant/a/b", RpcPayload.ord("station:|slot:/Plant", "a/b"));
    for (String scope : new String[] { "", null, "   " })
      try
      {
        RpcPayload.ord(scope, "a");
        fail("accepted scope " + scope);
      }
      catch (IllegalStateException expected)
      {
        assertTrue(expected.getMessage().contains("scope"));
      }
  }

  @Test
  public void aRefusalNeverEchoesTheInput()
  {
    try
    {
      RpcPayload.paths(Arrays.asList("secret\nvalue/.."));
      fail();
    }
    catch (IllegalArgumentException expected)
    {
      assertFalse(expected.getMessage().contains("secret"));
    }
  }
}
