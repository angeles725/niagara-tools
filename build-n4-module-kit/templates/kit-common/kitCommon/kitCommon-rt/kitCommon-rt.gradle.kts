/*
 * Copyright 2026 Example. All Rights Reserved.
 * kitCommon-rt — the kit-common cores (Baja-free, Java 8) the dashboard login and the service export call.
 */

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

description = "kitCommon rt — the kit-common cores: login screen choice, safe paths, CSV cells, bounded executor"

moduleManifest {
  moduleName.set("kitCommon")
  runtimeProfile.set(rt)
}

// The JACE runs Java 8: compile for it whatever JDK the build runs on.
tasks.withType<JavaCompile>().configureEach {
  options.release.set(8)
}

dependencies {
  nre(":nre")

  api(":baja")

  moduleTestImplementation(":test-wb")
  moduleTestImplementation("junit:junit:4.13.2")
}

tasks.named<Bajadoc>("bajadoc") {
  includePackage("com.example.kitCommon.model")
}
