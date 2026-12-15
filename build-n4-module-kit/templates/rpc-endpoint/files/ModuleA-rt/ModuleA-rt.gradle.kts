/*
 * Copyright 2026 Example. All Rights Reserved.
 * ModuleA-rt — an RPC endpoint (a read-only and a write method) (rt profile).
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

description = "ModuleA rt — an RPC endpoint (a read-only and a write method)"

moduleManifest {
  moduleName.set("ModuleA")
  runtimeProfile.set(rt)
}

dependencies {
  nre(":nre")

  api(":baja")

  moduleTestImplementation(":test-wb")
  moduleTestImplementation("junit:junit:4.13.2")
}

tasks.named<Bajadoc>("bajadoc") {
  includePackage("com.example.ModuleA")
}

// The browser caller (src/rc/js) goes into the jar as rc/js: a page reaches it as module://ModuleA/rc/js/... and
// RequireJS as nmodule/ModuleA/rc/js/... . Small plain scripts need no grunt build; add a -ux part, as
// templates/bajascript-data does, when the module grows a bajaux view (types/wb-widgets.md § -ux module JS toolchain).
tasks.named<Jar>("jar") {
  from("src/rc") {
    include("**/*")
    into("rc")
  }
}
