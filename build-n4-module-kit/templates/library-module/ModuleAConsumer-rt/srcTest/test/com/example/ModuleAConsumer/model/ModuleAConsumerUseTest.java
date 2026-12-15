/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleAConsumer.model;

import org.junit.Test;
import static org.junit.Assert.*;

/** Test of {@link ModuleAConsumerUse}: the consumer reaches the library only through ModuleA's wrapper. */
public class ModuleAConsumerUseTest
{
  @Test
  public void nameComesFromTheWrapper()
  {
    assertEquals("pump", ModuleAConsumerUse.name("{\"name\":\"pump\"}"));
  }
}
