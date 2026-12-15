/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.Arrays;
import java.util.regex.Pattern;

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

  /** A plain number: spreadsheets read it as a value, never as a formula, so it keeps its sign. */
  private static final Pattern NUMBER = Pattern.compile("[+-]?(\\d+(\\.\\d+)?|\\.\\d+)([eE][+-]?\\d+)?");

  /**
   * One output line: the name as a quoted CSV field. A name an operator wrote may start with {@code = + - @}, a tab or
   * a carriage return, which a spreadsheet runs as a formula (CSV injection); such a field gets a leading {@code '}.
   * A plain number such as {@code -5} is left as it is.
   */
  public static String line(String name)
  {
    String field = name;
    if (!field.isEmpty() && "=+-@\t\r".indexOf(field.charAt(0)) >= 0 && !NUMBER.matcher(field).matches())
      field = "'" + field;
    return '"' + field.replace("\"", "\"\"") + '"';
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
