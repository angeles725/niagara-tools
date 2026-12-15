/*
 * Copyright 2026 Example. All Rights Reserved.
 * ModuleAConsumer-rt — a consumer of the library module ModuleA-rt (rt profile, no palette).
 */

import com.tridium.gradle.plugins.module.util.ModulePart.RuntimeProfile.*

plugins {
  id("com.tridium.niagara-module")
  id("com.tridium.niagara-signing")
  id("com.tridium.convention.niagara-home-repositories")
}

description = "ModuleAConsumer rt — a consumer of the library module ModuleA"

moduleManifest {
  moduleName.set("ModuleAConsumer")
  runtimeProfile.set(rt)
}

dependencies {
  nre(":nre")
  api(":baja")

  // The shared library module, declared as a module dependency (api, never uberjar): the built module.xml gets a
  // <dependency> on ModuleA with a vendorVersion, the minimum version the station requires (read it in the built jar's
  // META-INF/module.xml). Do NOT also embed the library here: a second copy is shadowed or shadows it (corpus B1125).
  // Check the result with lint-third-party-jar.sh and module-package-overlap.sh.
  api(project(":ModuleA-rt"))

  moduleTestImplementation("junit:junit:4.13.2")
}
