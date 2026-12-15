# MODULE-MAP — ModuleA

modularity: strict

Read this map before editing: change only the files of the concern you are changing, and add a row (or a file to
a row) in the same change as a new file.

| Concern | Part | Files | Tests | Change here when |
|---|---|---|---|---|
| rpc | rt | ModuleA-rt/src/com/example/ModuleA/BModuleAEndpoint.java; ModuleA-rt/src/com/example/ModuleA/model/RpcAccess.java; ModuleA-rt/src/com/example/ModuleA/model/RpcPayload.java; ModuleA-rt/src/com/example/ModuleA/model/RpcReply.java | ModuleA-rt/srcTest/test/com/example/ModuleA/model/RpcAccessTest.java; ModuleA-rt/srcTest/test/com/example/ModuleA/model/RpcPayloadTest.java; ModuleA-rt/srcTest/test/com/example/ModuleA/model/RpcReplyTest.java | an RPC method, a bound on its payload, a permission decision or the reply shape changes |
| client | rt | ModuleA-rt/src/rc/js/rpcClient.js; ModuleA-rt/src/rc/js/rpcShape.js | ModuleA-rt/srcTest/rc/rpcClient.test.js; ModuleA-rt/srcTest/rc/rpcShape.test.js | the browser call, the chunk size (keep it equal to RpcPayload.MAX_PATHS) or the reply merge changes |
| plumbing | rt | ModuleA-rt/ModuleA-rt.gradle.kts; ModuleA-rt/module-include.xml; ModuleA-rt/module.palette; ModuleA-rt/module.lexicon; ModuleA-rt/module-permissions.xml | — | build, packaging, palette or lexicon only |
