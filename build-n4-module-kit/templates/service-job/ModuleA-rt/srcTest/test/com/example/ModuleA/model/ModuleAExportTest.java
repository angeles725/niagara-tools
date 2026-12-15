/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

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
  public void plainFileNamesPassAndPathsAreRefused()
  {
    assertTrue(ModuleAExport.isPlainFileName("export-1.csv"));
    for (String bad : new String[] { null, "", ".hidden", "../x.csv", "a/b.csv", "a b.csv", "x|y" })
      assertFalse("refused: " + bad, ModuleAExport.isPlainFileName(bad));
  }
}
