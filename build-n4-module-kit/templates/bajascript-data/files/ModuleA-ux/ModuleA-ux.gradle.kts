/*
 * Copyright 2026 Example. All Rights Reserved.
 * ModuleA-ux — the watch view of the data panel (ux profile: one bajaux widget as a plain script, no grunt).
 */

import com.tridium.gradle.plugins.bajadoc.task.Bajadoc
import com.tridium.gradle.plugins.module.util.ModulePart.RuntimeProfile.*

plugins {
  id("com.tridium.niagara-module")
  id("com.tridium.niagara-signing")
  id("com.tridium.bajadoc")
  id("com.tridium.niagara-jacoco")
  // Adds ":nre" to the "annotationProcessor" configurations: what the @AgentOn registration needs.
  id("com.tridium.niagara-annotation-processors")
  id("com.tridium.convention.niagara-home-repositories")
}

description = "ModuleA ux — the watch view of the data panel"

moduleManifest {
  moduleName.set("ModuleA")
  runtimeProfile.set(ux)
}

dependencies {
  nre(":nre")

  api(":baja")
  api(":web-rt")                  // BIJavaScript, JsInfo, BIFormFactorMax
  api(":bajaScript-ux")           // baja!, Subscriber, BatchResolve (the script's AMD dependencies)
  api(":bajaux-ux")               // bajaux/Widget
  api(project(":ModuleA-rt"))     // the panel type the view is an agent on
}

// Package src/rc into the jar as rc/: the widget is module://ModuleA/rc/js/ModuleAWatch.js, RequireJS id
// nmodule/ModuleA/rc/js/ModuleAWatch. One small widget needs no grunt build.
tasks.named<Jar>("jar") {
  from("src/rc") {
    include("**/*")
    into("rc")
  }
}

tasks.named<Bajadoc>("bajadoc") {
  includePackage("com.example.ModuleA.ux")
}
