/*
 * Copyright 2026 Example. All Rights Reserved.
 * ModuleA-rt — the history chart's read side: the pure decisions and the Baja adapter (rt profile).
 */

import com.tridium.gradle.plugins.bajadoc.task.Bajadoc
import com.tridium.gradle.plugins.module.util.ModulePart.RuntimeProfile.*

plugins {
  id("com.tridium.niagara-module")
  id("com.tridium.niagara-signing")
  id("com.tridium.bajadoc")
  id("com.tridium.niagara-jacoco")
  // Adds ":nre" to the "annotationProcessor" configurations: what slotomatic needs.
  id("com.tridium.niagara-annotation-processors")
  id("com.tridium.convention.niagara-home-repositories")
}

description = "ModuleA rt — the history chart's read side"

moduleManifest {
  moduleName.set("ModuleA")
  runtimeProfile.set(rt)
}

dependencies {
  nre(":nre")

  api(":baja")
  // BHistoryService, BHistoryDatabase, BIHistory and the trend records; BHistoryDatabase also implements
  // javax.baja.bql.BIRelational, so the compile class path needs bql-rt beside it (types/module-wiring.md).
  api(":history-rt")
  api(":bql-rt")

  moduleTestImplementation(":test-wb")
  moduleTestImplementation("junit:junit:4.13.2")
}

tasks.named<Bajadoc>("bajadoc") {
  includePackage("com.example.ModuleA.history")
}
