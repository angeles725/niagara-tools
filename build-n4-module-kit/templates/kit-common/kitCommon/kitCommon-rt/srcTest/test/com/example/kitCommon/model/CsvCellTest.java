/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.kitCommon.model;

import static org.junit.Assert.assertEquals;

import org.junit.Test;

/** Pure JUnit test for {@link CsvCell}; run it with {@code toolbelt/run-pure-test.sh --all}. */
public class CsvCellTest
{
  @Test
  public void aFieldIsQuotedAndItsQuotesDoubled()
  {
    assertEquals("\"say \"\"hi\"\"\"", CsvCell.quote("say \"hi\""));
  }

  @Test
  public void aCellThatStartsLikeAFormulaGetsALeadingApostrophe()
  {
    for (String lead : new String[] { "=", "+", "-", "@", "\t", "\r" })
      assertEquals("\"'" + lead + "x\"", CsvCell.quote(lead + "x"));
    assertEquals("\"'=HYPERLINK(\"\"http://h\"\")\"", CsvCell.quote("=HYPERLINK(\"http://h\")"));
  }

  @Test
  public void plainTextAndPlainNumbersAreUnchanged()
  {
    for (String plain : new String[] { "Zone 1", "a=b", "x-y", "-5", "+3.5", "-0.25", "1e-3", "7", "" })
      assertEquals("\"" + plain + "\"", CsvCell.quote(plain));
  }

  @Test
  public void aNullCellIsAnEmptyField()
  {
    assertEquals("\"\"", CsvCell.quote(null));
  }

  @Test
  public void neutraliseReturnsTheCellWithoutQuotes()
  {
    assertEquals("'=1+1", CsvCell.neutralise("=1+1"));
    assertEquals("-5", CsvCell.neutralise("-5"));
  }
}
