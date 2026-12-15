/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleAConsumer.model;

import com.example.ModuleA.model.ModuleAWrapper;

/** A consumer of the library module: it uses the wrapper, never the embedded library's own packages. */
public final class ModuleAConsumerUse
{
  private ModuleAConsumerUse() {}

  public static String name(String json)
  {
    return ModuleAWrapper.text(json, "name");
  }
}
