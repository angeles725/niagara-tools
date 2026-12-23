### Fixed — four lints no longer reject correct code (#1797)

- `lint-action-handler`: an annotation before a method or parameter (`@Override public void doGo()`) no longer hides
  the modifiers or the type that follow it.
- `lint-property-accessors`: accessors of superclasses in the same file count. When the superclass is declared elsewhere,
  a slot annotated `override = true` is clean, and a slot with no getter or setter at all is a WARN (may be inherited).
- `lint-deprecated-api`: a class literal or an array is not the deprecated `Collection` overload
  (`new Array<>(X.class)`); an argument whose type the file does not show is a WARN.
- `lint-nonexistent-api`: `getWorker().postAsync(` is a WARN when `getWorker()` is declared with another type, or is not
  declared and may be inherited from a superclass in another file.
