# MODULE-MAP — ModuleA

modularity: strict
type: library

Read this map before editing: change only the files of the concern you are changing, and add a row (or a file to
a row) in the same change as a new file. `type: library` declares a module that is depended on, never dragged onto
a palette (`types/utility-lib.md` § 6). It wraps one third-party library and a consumer module depends on it
(`types/third-party-libraries.md`).

| Concern | Part | Files | Tests | Change here when |
|---|---|---|---|---|
| wrapper | rt | ModuleA-rt/src/com/example/ModuleA/model/ModuleAWrapper.java | ModuleA-rt/srcTest/test/com/example/ModuleA/model/ModuleAWrapperTest.java | the wrapped library's calls change; the consumers see only this class |
| consumer | rt | ModuleAConsumer-rt/src/com/example/ModuleAConsumer/model/ModuleAConsumerUse.java | ModuleAConsumer-rt/srcTest/test/com/example/ModuleAConsumer/model/ModuleAConsumerUseTest.java | the consumer's use of the wrapper changes |
| plumbing | rt | ModuleA-rt/ModuleA-rt.gradle.kts; ModuleA-rt/module-include.xml; ModuleA-rt/module-permissions.xml; ModuleA-rt/third-party/LICENSE-gson.txt; ModuleA-rt/third-party/THIRD-PARTY.md; ModuleAConsumer-rt/ModuleAConsumer-rt.gradle.kts; ModuleAConsumer-rt/module-include.xml | — | build, packaging, the wrapped library's version or its licence files (copy its LICENSE and NOTICE verbatim and update the notice); `api(project(":ModuleA-rt"))` of the consumer is the minimum-version dependency |
