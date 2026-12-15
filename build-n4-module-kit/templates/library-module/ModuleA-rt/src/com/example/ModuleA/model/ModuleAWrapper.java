/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import com.google.gson.JsonObject;
import com.google.gson.JsonParser;

/**
 * The module's one door to the embedded JSON library: a consumer module calls this class and never imports
 * {@code com.google.gson}, so the library can be relocated or replaced without touching the consumers.
 */
public final class ModuleAWrapper
{
  private ModuleAWrapper() {}

  /** Reads the string member {@code member} of the JSON object {@code json}; null when it is absent. */
  public static String text(String json, String member)
  {
    JsonObject o = JsonParser.parseString(json).getAsJsonObject();
    return o.has(member) ? o.get(member).getAsString() : null;
  }
}
