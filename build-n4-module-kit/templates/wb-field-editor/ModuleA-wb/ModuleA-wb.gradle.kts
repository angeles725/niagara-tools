/*
 * Copyright 2026 Example. All Rights Reserved.
 * ModuleA-wb — the Workbench field editor for the range value (wb profile).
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
  // A -wb part does not inherit this plugin from the -rt part: without it ":baja" and ":web" do not resolve
  // ("Could not resolve :baja" at Gradle sync time; types/wb-widgets.md).
  id("com.tridium.convention.niagara-home-repositories")
}

description = "ModuleA wb — the Workbench field editor for the range value"

moduleManifest {
  moduleName.set("ModuleA")
  runtimeProfile.set(wb)
}

dependencies {
  nre(":nre")

  api(":baja")
  api(":workbench-wb")                   // BWbFieldEditor, CannotSaveException
  api(":bajaui-wb")                      // BGridPane, BLabel (the editor is a widget)
  api(project(":ModuleA-rt"))        // the value type the editor is an agent on, and the range rule

  moduleTestImplementation(":test-wb")
  moduleTestImplementation("junit:junit:4.13.2")
}

tasks.named<Bajadoc>("bajadoc") {
  includePackage("com.example.ModuleA.wb")
}
