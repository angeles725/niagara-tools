/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.io.IOException;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;
import org.junit.Test;
import static org.junit.Assert.*;

/** Pure JUnit test for {@link ModuleAExport}; run it with {@code toolbelt/run-pure-test.sh}. */
public class ModuleAExportTest
{
  @Test
  public void splitTrimsAndDropsEmptyEntries()
  {
    assertArrayEquals(new String[] { "a", "b c" }, ModuleAExport.split(" a, ,b c ,"));
    assertEquals(0, ModuleAExport.split(null).length);
    assertEquals(0, ModuleAExport.split("").length);
  }

  @Test
  public void lineQuotesTheField()
  {
    assertEquals("\"say \"\"hi\"\"\"", ModuleAExport.line("say \"hi\""));
  }

  @Test
  public void lineNeutralisesFormulaCells()
  {
    for (String lead : new String[] { "=", "+", "-", "@", "\t", "\r" })
      assertEquals("\"'" + lead + "x\"", ModuleAExport.line(lead + "x"));
    assertEquals("\"'=HYPERLINK(\"\"http://h\"\")\"", ModuleAExport.line("=HYPERLINK(\"http://h\")"));
  }

  @Test
  public void linePlainTextAndNumbersAreUnchanged()
  {
    for (String plain : new String[] { "Zone 1", "a=b", "x-y", "-5", "+3.5", "-0.25", "1e-3", "7", "" })
      assertEquals("\"" + plain + "\"", ModuleAExport.line(plain));
  }

  @Test
  public void progressIsLoggedEveryNthRowAndOnTheLast()
  {
    int n = ModuleAExport.LOG_EVERY;
    assertFalse(ModuleAExport.logRow(0, 3 * n + 1));
    assertTrue(ModuleAExport.logRow(n - 1, 3 * n + 1));
    assertFalse(ModuleAExport.logRow(n, 3 * n + 1));
    assertTrue(ModuleAExport.logRow(3 * n, 3 * n + 1));
    assertTrue(ModuleAExport.logRow(0, 1));
  }

  @Test
  public void aListWithinTheCapPassesAndOneNamePastItIsRefusedWithBothNumbers()
  {
    ModuleAExport.requireWithinCap(0);
    ModuleAExport.requireWithinCap(ModuleAExport.MAX_NAMES);   // the limit itself is allowed
    try
    {
      ModuleAExport.requireWithinCap(ModuleAExport.MAX_NAMES + 1);
      fail("one name past the cap is refused");
    }
    catch (IllegalArgumentException expected)
    {
      assertEquals("pointNames lists " + (ModuleAExport.MAX_NAMES + 1) + " names; the limit is " + ModuleAExport.MAX_NAMES
          + ": export it in parts", expected.getMessage());
    }
  }

  @Test
  public void anExistingExportIsRefusedUnlessOverwriteIsSet()
  {
    try
    {
      ModuleAExport.requireMayWrite("export-1.csv", true, false);
      fail("an existing export is refused without the overwrite flag");
    }
    catch (IllegalStateException expected)
    {
      assertEquals("export-1.csv already exists; set overwrite to replace it", expected.getMessage());
    }
  }

  @Test
  public void aNewExportAndAFlaggedOverwriteArePermitted()
  {
    // {exists, overwrite}: nothing there (the first export), and the operator asked for the replacement
    for (boolean[] c : new boolean[][] { { false, false }, { false, true }, { true, true } })
    {
      try
      {
        ModuleAExport.requireMayWrite("export-1.csv", c[0], c[1]);
      }
      catch (IllegalStateException refused)
      {
        fail("permitted with exists=" + c[0] + " overwrite=" + c[1] + ": " + refused.getMessage());
      }
    }
  }

  @Test
  public void plainFileNamesPassAndPathsAreRefused()
  {
    assertTrue(ModuleAExport.isPlainFileName("export-1.csv"));
    for (String bad : new String[] { null, "", ".hidden", "../x.csv", "a/b.csv", "a b.csv", "x|y" })
      assertFalse("refused: " + bad, ModuleAExport.isPlainFileName(bad));
  }

  @Test
  public void onlyACsvNameWithAStemIsAccepted()
  {
    assertTrue(ModuleAExport.isPlainFileName("a.b_c-1.csv"));
    for (String bad : new String[] { "config.bog", "export", "export.txt", "x.csv.bog", "x.csv.", ".csv", "csv", "x.CSV" })
      assertFalse("refused: " + bad, ModuleAExport.isPlainFileName(bad));
  }

  @Test
  public void aSecondExportOfTheSameFileIsRefusedWhileOneRuns()
    throws IOException
  {
    FakeFiles f = new FakeFiles("d.csv", "d.csv.tmp");
    try (ModuleAExport.Claim first = ModuleAExport.claim("d.csv"))
    {
      first.holds("d.csv.tmp", f);
      for (String same : new String[] { "d.csv", "D.CSV" })   // one file on a Windows station
      {
        try
        {
          ModuleAExport.claim(same);
          fail("a second export of " + same + " is refused");
        }
        catch (IllegalStateException expected)
        {
          assertEquals(same + " is already being exported; start it again when that job ends", expected.getMessage());
        }
      }
      ModuleAExport.claim("other.csv").close();   // another file is not held back
      assertEquals("the running export keeps its temp file", new HashSet<String>(java.util.Arrays.asList("d.csv", "d.csv.tmp")),
          f.files);
    }
    ModuleAExport.claim("d.csv").close();   // released when the first one ended
  }

  @Test
  public void aFailedOrCancelledExportRemovesItsTempFileAndReleasesTheName()
  {
    FakeFiles f = new FakeFiles("d.csv", "d.csv.tmp");
    try (ModuleAExport.Claim claim = ModuleAExport.claim("d.csv"))
    {
      claim.holds("d.csv.tmp", f);
      throw new RuntimeException("cancelled");
    }
    catch (Exception expected)
    {
      assertEquals("cancelled", expected.getMessage());
    }
    assertEquals(new HashSet<String>(java.util.Arrays.asList("d.csv")), f.files);
    ModuleAExport.claim("d.csv").close();
  }

  @Test
  public void anInstalledExportLeavesNothingToRemove()
    throws IOException
  {
    FakeFiles f = new FakeFiles("d.csv.tmp");
    try (ModuleAExport.Claim claim = ModuleAExport.claim("d.csv"))
    {
      claim.holds("d.csv.tmp", f);
      ModuleAExport.replace("d.csv.tmp", "d.csv", "d.csv.bak", f);
    }
    assertEquals(new HashSet<String>(java.util.Arrays.asList("d.csv")), f.files);
    assertEquals(java.util.Arrays.asList("move d.csv.tmp d.csv"), f.calls);
  }

  /** Windows rename semantics: a move onto an existing destination fails (a POSIX overwrite fake would hide the bug). */
  private static final class FakeFiles implements ModuleAExport.FileOps
  {
    final Set<String> files = new HashSet<String>();
    final List<String> calls = new ArrayList<String>();
    String failMove;   // the first move onto this path throws (then the fault is gone)

    FakeFiles(String... names) { for (String n : names) files.add(n); }

    public boolean exists(String p) { return files.contains(p); }

    public void delete(String p) { calls.add("delete " + p); files.remove(p); }

    public void move(String from, String to) throws IOException
    {
      calls.add("move " + from + " " + to);
      if (to.equals(failMove)) { failMove = null; throw new IOException("Move: " + from + " -> " + to); }
      if (files.contains(to) || !files.contains(from)) throw new IOException("Move: " + from + " -> " + to);
      files.remove(from);
      files.add(to);
    }
  }

  @Test
  public void replaceSwapsTheSyncedFileInAndDropsTheBackup()
    throws IOException
  {
    FakeFiles f = new FakeFiles("d.tmp", "d");
    ModuleAExport.replace("d.tmp", "d", "d.bak", f);
    assertEquals(new HashSet<String>(java.util.Arrays.asList("d")), f.files);
    assertEquals(java.util.Arrays.asList("move d d.bak", "move d.tmp d", "delete d.bak"), f.calls);
  }

  @Test
  public void replaceClearsAStaleBackupFirstAndNeedsNoBackupOnAFirstExport()
    throws IOException
  {
    FakeFiles f = new FakeFiles("d.tmp", "d", "d.bak");
    ModuleAExport.replace("d.tmp", "d", "d.bak", f);
    assertEquals("delete d.bak", f.calls.get(0));
    assertEquals(new HashSet<String>(java.util.Arrays.asList("d")), f.files);

    FakeFiles first = new FakeFiles("d.tmp");
    ModuleAExport.replace("d.tmp", "d", "d.bak", first);
    assertEquals(new HashSet<String>(java.util.Arrays.asList("d")), first.files);
    assertEquals(java.util.Arrays.asList("move d.tmp d"), first.calls);
  }

  @Test
  public void aFailedMoveRestoresTheOldExportAndKeepsTheTempFile()
  {
    FakeFiles f = new FakeFiles("d.tmp", "d");
    f.failMove = "d";
    try
    {
      ModuleAExport.replace("d.tmp", "d", "d.bak", f);
      fail("the move failure is rethrown");
    }
    catch (IOException expected)
    {
      assertEquals(new HashSet<String>(java.util.Arrays.asList("d", "d.tmp")), f.files);   // old d back, tmp kept
    }
  }
}
