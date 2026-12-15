/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import com.example.kitCommon.model.CsvCell;
import java.util.Arrays;

/**
 * ModuleAExport — the export's decisions, zero-Baja so a plain JUnit test runs them without a station.
 */
public final class ModuleAExport
{
  /** The job logs one message per this many rows (and on the last), not one per row. */
  public static final int LOG_EVERY = 100;

  private ModuleAExport() {}

  /** True when row {@code i} (0-based) of {@code total} gets a log message: every {@link #LOG_EVERY}th and the last. */
  public static boolean logRow(int i, int total)
  {
    return (i + 1) % LOG_EVERY == 0 || i + 1 == total;
  }

  /** The names of a comma-separated list: each trimmed, empty entries dropped; null is an empty list. */
  public static String[] split(String csv)
  {
    if (csv == null) return new String[0];
    return Arrays.stream(csv.split(",")).map(String::trim).filter(s -> !s.isEmpty()).toArray(String[]::new);
  }

  /**
   * One output line: the name as a quoted CSV field, formula-safe: a name an operator wrote may start with
   * {@code = + - @}, a tab or a carriage return, which a spreadsheet runs as a formula; such a field gets a leading
   * {@code '} (kitCommon-rt {@link CsvCell}). A plain number such as {@code -5} is left as it is.
   */
  public static String line(String name)
  {
    return CsvCell.quote(name);
  }

  /**
   * True for a plain file name: letters, digits, '.', '_' and '-', not starting with '.'. The name is an
   * operator-writable slot that becomes a station file ORD, so a path or an ORD separator is refused.
   */
  public static boolean isPlainFileName(String name)
  {
    return name != null && name.matches("[A-Za-z0-9_-][A-Za-z0-9._-]*");
  }
}
