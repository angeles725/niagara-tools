/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link JsonOut}: the escaping and the byte cap every body of the servlet goes through. */
public class JsonOutTest
{
  @Test
  public void textIsEscapedSoItCannotBreakOutOfItsString()
  {
    assertEquals("\"a\\\"b\\\\c\"", JsonOut.quote("a\"b\\c"));
    assertEquals("\"\\u000a\\u0009\\u0000\"", JsonOut.quote("\n\t\u0000"));
    assertEquals("\"\\u003c/script\\u003e\\u0026\"", JsonOut.quote("</script>&"));
    assertEquals("\"\\u2028\\u2029\"", JsonOut.quote("\u2028\u2029"));
    assertEquals("null", JsonOut.quote(null));
  }

  @Test
  public void theContentTypeIsJsonWithACharset()
  {
    assertEquals("application/json;charset=UTF-8", JsonOut.CONTENT_TYPE);
  }

  @Test
  public void theResponseSizeIsCappedAtTheEdgeInBytes() throws Exception
  {
    JsonOut exact = new JsonOut(5);
    exact.raw("12345");
    assertEquals("12345", exact.toString());
    try
    {
      exact.raw("6");
      fail("went over the cap");
    }
    catch (JsonOut.TooLarge expected)
    {
      assertEquals("12345", exact.toString());   // nothing of the refused piece is kept
    }
  }

  @Test
  public void theCapCountsBytesNotCharacters()
  {
    JsonOut out = new JsonOut(5);
    try
    {
      out.raw("\u00e9\u00e9\u00e9");   // 3 chars, 6 bytes in UTF-8
      fail("went over the cap");
    }
    catch (JsonOut.TooLarge expected)
    {
      assertEquals("", out.toString());
    }
  }
}
