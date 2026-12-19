// Copyright 2026 Angeles. All Rights Reserved.

import com.tridium.gradle.plugins.bajadoc.task.Bajadoc
import com.tridium.gradle.plugins.module.util.ModulePart.RuntimeProfile.*

plugins {
  id("com.tridium.niagara-module")
  id("com.tridium.niagara-signing")
  id("com.tridium.bajadoc")
  id("com.tridium.niagara-jacoco")
  id("com.tridium.niagara-annotation-processors")
  id("com.tridium.convention.niagara-home-repositories")
}

description = "NextProbe displays two simulated Celsius samples in Fahrenheit"

moduleManifest {
  moduleName.set("NextProbe")
  runtimeProfile.set(rt)
}

dependencies {
  nre(":nre")
  api(":baja")
}

tasks.named<Bajadoc>("bajadoc") {
  includePackage("com.angeles.NextProbe")
}
