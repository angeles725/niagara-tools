/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.kitCommon.model;

import java.util.regex.Pattern;

/**
 * CsvCell — formula-safe CSV cells. A name an operator wrote may start with {@code = + - @}, a tab or a carriage
 * return, which a spreadsheet runs as a formula; such a cell gets a leading apostrophe. A plain number such as
 * {@code -5} keeps its sign. Pure Java.
 */
public final class CsvCell
{
  /** A plain number: spreadsheets read it as a value, never as a formula. */
  private static final Pattern NUMBER = Pattern.compile("[+-]?(\\d+(\\.\\d+)?|\\.\\d+)([eE][+-]?\\d+)?");

  private CsvCell() {}

  /** The cell text with a leading apostrophe when a spreadsheet would run it as a formula; null is empty. */
  public static String neutralise(String cell)
  {
    if (cell == null) return "";
    if (!cell.isEmpty() && "=+-@\t\r".indexOf(cell.charAt(0)) >= 0 && !NUMBER.matcher(cell).matches())
      return "'" + cell;
    return cell;
  }

  /** One quoted CSV field: the cell neutralised, its quotes doubled. */
  public static String quote(String cell)
  {
    return '"' + neutralise(cell).replace("\"", "\"\"") + '"';
  }
}
