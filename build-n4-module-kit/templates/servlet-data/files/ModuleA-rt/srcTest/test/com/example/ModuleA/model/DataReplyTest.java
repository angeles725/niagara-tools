/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link DataReply}: the JSON bodies the servlet writes. */
public class DataReplyTest
{
  @Test
  public void aReadIsOneObjectWithARowPerPathInOrder() throws Exception
  {
    List<DataReply.Row> rows = Arrays.asList(DataReply.Row.value("b", 1.5), DataReply.Row.error("a", "not-found"));
    assertEquals("{\"ok\":true,\"count\":2,\"points\":[{\"path\":\"b\",\"ok\":true,\"value\":1.5},"
        + "{\"path\":\"a\",\"ok\":false,\"error\":\"not-found\"}]}", DataReply.points(rows));
  }

  @Test
  public void anErrorIsJsonToo()
  {
    assertEquals("{\"ok\":false,\"error\":\"session\"}", DataReply.error("session"));
  }

  @Test
  public void aNumberJsonCannotCarryBecomesAnErrorRow() throws Exception
  {
    for (double bad : new double[] { Double.NaN, Double.POSITIVE_INFINITY, Double.NEGATIVE_INFINITY })
      assertEquals("{\"ok\":true,\"count\":1,\"points\":[{\"path\":\"p\",\"ok\":false,\"error\":\"bad-value\"}]}",
          DataReply.points(Arrays.asList(DataReply.Row.value("p", bad))));
  }

  @Test
  public void aReplyThatOutgrowsTheCapIsRefusedNotTruncated()
  {
    List<DataReply.Row> rows = new ArrayList<DataReply.Row>();
    for (int i = 0; i < 2000; i++) rows.add(DataReply.Row.value("Plant/Equipment" + i + "/Out", i));
    try
    {
      DataReply.points(rows);
      fail("a reply over " + JsonOut.MAX_BYTES + " bytes was produced");
    }
    catch (JsonOut.TooLarge expected)
    {
      assertEquals(413, DataReply.TOO_LARGE_STATUS);
    }
  }

  @Test
  public void aFullReadOfTheMostPathsFitsTheCap() throws Exception
  {
    List<DataReply.Row> rows = new ArrayList<DataReply.Row>();
    for (int i = 0; i < DataQuery.MAX_PATHS; i++)
    {
      StringBuilder p = new StringBuilder();
      for (int k = 0; k < DataQuery.MAX_PATH_LENGTH; k++) p.append('a');
      rows.add(DataReply.Row.value(p.toString(), 1.0e300));
    }
    assertTrue(DataReply.points(rows).length() < JsonOut.MAX_BYTES);
  }
}
