/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.Arrays;
import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link DataQuery}; run it with {@code toolbelt/run-pure-test.sh}. */
public class DataQueryTest
{
  private static void rejected(String... raw)
  {
    try
    {
      DataQuery.paths(raw);
      fail("accepted: " + Arrays.toString(raw));
    }
    catch (IllegalArgumentException expected)
    {
      assertNotNull(expected.getMessage());
    }
  }

  @Test
  public void theBoundsArePinned()
  {
    assertEquals(50, DataQuery.MAX_PATHS);
    assertEquals(200, DataQuery.MAX_PATH_LENGTH);
  }

  @Test
  public void relativePathsPassInOrder()
  {
    assertEquals(Arrays.asList("Plant/Fan1", "a.b/c_d$20e"), DataQuery.paths(new String[] { "Plant/Fan1", "a.b/c_d$20e" }));
  }

  @Test
  public void noPathOrTooManyIsRefusedAtTheEdge()
  {
    rejected((String[]) null);
    rejected();
    String[] max = new String[DataQuery.MAX_PATHS];
    for (int i = 0; i < max.length; i++) max[i] = "p" + i;
    assertEquals(DataQuery.MAX_PATHS, DataQuery.paths(max).size());
    String[] over = Arrays.copyOf(max, max.length + 1);
    over[max.length] = "one-too-many";
    rejected(over);
  }

  @Test
  public void aPathThatEscapesTheScopeIsRefused()
  {
    for (String bad : new String[] { "", "/Plant", "Plant/../Admin", "..", ".", "a//b", "a/", "slot:/Plant", "a|b", "a b", "a\nb",
                                     "station:|slot:/x", null })
      rejected(bad);
  }

  @Test
  public void aLongPathIsRefusedAtTheEdge()
  {
    StringBuilder s = new StringBuilder();
    for (int i = 0; i < DataQuery.MAX_PATH_LENGTH; i++) s.append('a');
    assertEquals(1, DataQuery.paths(new String[] { s.toString() }).size());
    rejected(s.append('a').toString());
  }

  @Test
  public void theOrdIsTheScopePlusThePath()
  {
    assertEquals("station:|slot:/Plant/Fan1", DataQuery.ord("station:|slot:/Plant/", "Fan1"));
    assertEquals("station:|slot:/Plant/a/b", DataQuery.ord("station:|slot:/Plant", "a/b"));
    for (String scope : new String[] { "", null, "  " })
      try
      {
        DataQuery.ord(scope, "a");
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
      DataQuery.paths(new String[] { "secret\nvalue/.." });
      fail();
    }
    catch (IllegalArgumentException expected)
    {
      assertFalse(expected.getMessage().contains("secret"));
    }
  }
}
