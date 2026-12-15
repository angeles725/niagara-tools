### Changed — stub-compile emulates slotomatic output, and the guide sketches are tagged

- `stub-compile` compiles a COPY of each annotated source (templates, fixtures, snippets), in a scratch directory and
  never in the kit tree, with the members `:slotomatic` would generate: for `@NiagaraProperty` the `Property` constant
  and `get<Name>()` / `set<Name>(..)` (a `boolean`, `int`, `long`, `float`, `double` or `String` property, written
  `BString` or `baja:String` too, is a primitive or `String`; any other type stays), for `@NiagaraAction` the `Action`
  constant and the invoker (`BR name(BP parameter)`), for `@NiagaraTopic` the `Topic` and `fire<Name>`, and for
  `@NiagaraType` `TYPE` and `getType()`. Bodies throw. A member the source writes by hand is not added twice. A wrong
  accessor name or a wrong slot type still fails, with the line of the original file (#1571 item 1).
- The template and fixture baseline goes from 21 failing files to 3 (a fixture test missing `throws`, and two
  station-test templates that carry placeholders); the 18 others failed only for the absent slotomatic output.
- A snippet that declares its own class and fails now fails: it was dropped from the second round and passed. A name the
  JDK supplies (`IOException`, `Arrays`) is no longer imported from a stub library that declares one of its own.
- Guide fences that are fragments or sketches (context variables, `...` elisions, members outside a class, `BMy*`
  placeholders) are tagged `java-pseudo` (109 fences); `BOrdList.make(..)` replaces `new BOrdList(..)` (the constructor
  is private), the Java 9 `List.of` and `Path.of` of two test snippets are `Arrays.asList` and `Paths.get`, and
  missing imports are added to three test snippets. The snippet baseline goes from 86 failing fences to 1
  (`BFacets.UNITS_EXPONENT` does not exist in 4.15.6.20).
