/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.history.model;

import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link HistoryAnswer}: the status and the fixed body of every way a read can end. */
public class HistoryAnswerTest
{
  private static void is(HistoryAnswer a, int status, String error)
  {
    assertEquals(status, a.status);
    assertEquals("{\"error\":\"" + error + "\"}", a.body);
  }

  @Test
  public void everyRefusalIsAStatusAndAFixedText()
  {
    is(HistoryAnswer.badRequest("id must look like /station/history"), 400, "id must look like /station/history");
    is(HistoryAnswer.notFound(), 404, "no such history");
    is(HistoryAnswer.forbidden(), 403, "no read permission on this history");
    is(HistoryAnswer.notNumeric(), 422, "the history does not hold numbers");
    is(HistoryAnswer.unavailable(), 503, "the history service is not available");
  }

  @Test
  public void anOkAnswerCarriesTheBodyAsGiven()
  {
    HistoryAnswer a = HistoryAnswer.ok("{\"t\":[]}");
    assertEquals(200, a.status);
    assertEquals("{\"t\":[]}", a.body);
  }

  @Test
  public void aRefusalNeverEchoesTheRequestedId()
  {
    assertFalse(HistoryAnswer.notFound().body.contains("/"));
    assertFalse(HistoryAnswer.forbidden().body.contains("/"));
  }
}
