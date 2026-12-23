/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import com.example.kitCommon.model.CsvCell;
import java.io.IOException;
import java.util.Arrays;
import java.util.Locale;
import java.util.Set;
import java.util.concurrent.ConcurrentHashMap;

/**
 * ModuleAExport — the export's decisions, zero-Baja so a plain JUnit test runs them without a station.
 */
public final class ModuleAExport
{
  /** The job logs one message per this many rows (and on the last), not one per row. */
  public static final int LOG_EVERY = 100;

  /**
   * The most names one export takes. {@code pointNames} is an operator-writable slot, so its size is not the
   * module's to trust: a list past this is refused, never cut short (a silently partial export is worse than none).
   * Raise it for a module whose lists are longer; the rows stream to the file, so the cost is the run time.
   */
  public static final int MAX_NAMES = 1000;

  private ModuleAExport() {}

  /** True when row {@code i} (0-based) of {@code total} gets a log message: every {@link #LOG_EVERY}th and the last. */
  public static boolean logRow(int i, int total)
  {
    return (i + 1) % LOG_EVERY == 0 || i + 1 == total;
  }

  /** Throws when {@code count} names are more than {@link #MAX_NAMES}; the message names both numbers. */
  public static void requireWithinCap(int count)
  {
    if (count > MAX_NAMES)
      throw new IllegalArgumentException("pointNames lists " + count + " names; the limit is " + MAX_NAMES
          + ": export it in parts");
  }

  /**
   * Refuses to replace an export that is already there unless the {@code overwrite} slot, which needs admin to write,
   * is set: the file name is an operator-writable slot, so a run must not silently clobber an export. Throws before
   * a row is written; the existing file is not touched.
   */
  public static void requireMayWrite(String fileName, boolean exists, boolean overwrite)
  {
    if (exists && !overwrite)
      throw new IllegalStateException(fileName + " already exists; set overwrite to replace it");
  }

  /** The files being exported now, in lower case: a station on Windows does not tell {@code a.csv} from {@code A.csv}. */
  private static final Set<String> RUNNING = ConcurrentHashMap.newKeySet();

  /**
   * One export at a time per file, so no two runs write one temporary file or interleave their {@link #replace}: a
   * second run throws here, before it touches anything. Close the claim (try-with-resources) however the run ends.
   */
  public static Claim claim(String fileName)
  {
    String held = fileName.toLowerCase(Locale.ROOT);
    if (!RUNNING.add(held))
      throw new IllegalStateException(fileName + " is already being exported; start it again when that job ends");
    return new Claim(held);
  }

  /** A running export's hold on its file name and on its temporary file. */
  public static final class Claim
    implements AutoCloseable
  {
    private final String held;
    private String tmp;
    private FileOps ops;

    private Claim(String held) { this.held = held; }

    /** Names the temporary file this run created; {@link #close} removes it if it is still there. */
    public void holds(String tmp, FileOps ops)
    {
      this.tmp = tmp;
      this.ops = ops;
    }

    /** After a failed or cancelled run the temporary file is left over and is removed; an installed one is gone. */
    @Override
    public void close()
    {
      try
      {
        if (tmp != null && ops.exists(tmp)) ops.delete(tmp);
      }
      catch (IOException | RuntimeException ignored)
      {
        // best effort: the run's own failure is the one to report, and the next run writes over the leftover
      }
      finally
      {
        RUNNING.remove(held);
      }
    }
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

  /** The file operations {@link #replace} needs; the job backs it with the station file space. */
  public interface FileOps
  {
    boolean exists(String path) throws IOException;

    void delete(String path) throws IOException;

    /** Moves {@code from} to {@code to}; an existing {@code to} is an error, as on Windows. */
    void move(String from, String to) throws IOException;
  }

  /**
   * Replaces {@code dest} by the synced file {@code tmp} without a moment with no valid copy (types/logic.md § Atomic
   * file replace): clear a stale {@code bak}, move {@code dest} to {@code bak}, move {@code tmp} to {@code dest}, then
   * drop {@code bak}. A failed move restores {@code bak} and keeps {@code tmp}; a failed last delete is ignored.
   */
  public static void replace(String tmp, String dest, String bak, FileOps ops)
    throws IOException
  {
    if (ops.exists(bak)) ops.delete(bak);
    boolean hadDest = ops.exists(dest);
    if (hadDest) ops.move(dest, bak);
    try
    {
      ops.move(tmp, dest);
    }
    catch (IOException | RuntimeException e)
    {
      if (hadDest)
      {
        try { ops.move(bak, dest); }
        catch (IOException | RuntimeException ignored) { /* best effort: bak stays for the next run */ }
      }
      throw e;
    }
    if (hadDest)
    {
      try { ops.delete(bak); }
      catch (IOException | RuntimeException ignored) { /* best effort: a stale bak is cleared by the next run */ }
    }
  }

  /**
   * True for a plain {@code .csv} file name: letters, digits, '.', '_' and '-', not starting with '.', ending in
   * {@code .csv}. The name is an operator-writable slot that becomes a station file ORD, so a path or an ORD separator
   * is refused, and so is any other extension: an export must never land on {@code config.bog} or another station file.
   */
  public static boolean isPlainFileName(String name)
  {
    return name != null && name.matches("[A-Za-z0-9_-][A-Za-z0-9._-]*\\.csv");
  }
}
