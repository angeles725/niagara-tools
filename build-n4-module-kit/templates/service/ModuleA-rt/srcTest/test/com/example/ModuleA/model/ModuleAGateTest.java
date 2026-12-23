/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertTrue;

import org.junit.Test;

public class ModuleAGateTest
{
  private final ModuleAGate gate = new ModuleAGate();

  @Test
  public void noWorkBeforeStart()
  {
    assertFalse(gate.mayWork(true));
  }

  @Test
  public void worksOnlyWhileOperational()
  {
    gate.start();
    assertTrue(gate.mayWork(true));
    assertFalse(gate.mayWork(false));
  }

  @Test
  public void noWorkAfterStop()
  {
    gate.start();
    gate.stop();
    assertFalse(gate.mayWork(true));
  }
}
