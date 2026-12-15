/*
 * Copyright 2026 Example. All Rights Reserved.
 * ModuleA-rt — a library module that wraps one third-party library (rt profile, no palette).
 * Guide: types/third-party-libraries.md.
 */

import com.tridium.gradle.plugins.module.util.ModulePart.RuntimeProfile.*

plugins {
  // The Niagara Module plugin configures the "moduleManifest" extension and the "jar" task.
  id("com.tridium.niagara-module")

  // The signing plugin signs the module jar, the embedded library's classes included.
  id("com.tridium.niagara-signing")

  // The niagara_home repositories convention plugin configures !bin/ext and !modules as flat-file Maven repositories.
  id("com.tridium.convention.niagara-home-repositories")
}

description = "ModuleA rt — a library module that wraps one third-party library"

moduleManifest {
  moduleName.set("ModuleA")
  runtimeProfile.set(rt)
}

dependencies {
  nre(":nre")

  // Niagara module dependencies: baja only
  api(":baja")

  // The embedded library. `uberjar` copies every class of the jar into this module jar under its own package names
  // (the plugin has no relocation step); the jar is resolved from Maven Central, so the build needs network or a
  // mirror. A library compiled above class major 52 (Java 8) fails at station start: run lint-third-party-jar.sh.
  uberjar("com.google.code.gson:gson:2.10.1")

  // Check first: a library already in <niagara_home>/bin/ext is `nre("group:artifact")` with no version, never embedded.

  // The tests call the library through the wrapper: it must be on the test class path too.
  testUberjar("com.google.code.gson:gson:2.10.1")
  moduleTestImplementation("junit:junit:4.13.2")
}

// Licence: the library's LICENSE (and NOTICE, when it ships one) travel inside the module jar, under META-INF/.
tasks.named<Jar>("jar") {
  from("third-party") { into("META-INF") }
}

// Relocation (optional, NOT provided by the Niagara plugin and not verified by the kit's build): when this module and
// another module on the same station would carry the same library, move its package under this module's own package
// with the Shadow plugin, as in types/third-party-libraries.md § Relocation:
//   plugins { id("com.github.johnrengelman.shadow") version "7.1.2" }
//   tasks.named<com.github.jengelman.gradle.plugins.shadow.tasks.ShadowJar>("shadowJar") {
//     relocate("com.google.gson", "com.example.ModuleA.shaded.gson")
//   }
// Without it, lint-third-party-jar.sh WARNs `unrelocated: com/google/gson` and module-package-overlap.sh shows the clash.
