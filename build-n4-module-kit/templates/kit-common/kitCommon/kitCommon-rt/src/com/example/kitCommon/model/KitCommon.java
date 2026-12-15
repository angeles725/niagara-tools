/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.kitCommon.model;

/**
 * KitCommon — the version of the shared kit-common cores. A change to a core bumps it and adds a section to
 * CHANGELOG.md (and UPGRADE.md when a consumer must act); a consumer's floor is the major.minor of the module
 * version (types/third-party-libraries.md, templates/kit-common/UPGRADE.md). Pure Java, Java 8.
 */
public final class KitCommon
{
  /** Semantic version of the cores: MAJOR for a changed signature, MINOR for an addition, PATCH for a fix. */
  public static final String VERSION = "1.0.0";

  private KitCommon() {}
}
