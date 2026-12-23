<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 1 -->
# 2026-12-22 · kit · java-names-roles

**Session**: JavaNames (#1847) renamed the key of an annotation because a local had the same name
**Delta count**: 1

## What happened
In `@Ann(var0 = "X")` the word before `=` is an element of `Ann`, not a variable. JavaNames read every plain word as a variable, so
the key followed the rename of a parameter `var0` and another element got the value. An independent audit found it.

## Evidence
`tests/java-names.bats`, "a word that is not a variable never follows a rename": annotation keys and values, `case` labels of an enum,
and a class called `var1` used in every type position. It failed before the fix. No view of the N4 corpus had the pattern.

## Proposed kit deltas
| # | Delta | Target |
|---|---|---|
| Δ1 | When a rule was applied to the wrong kind of input, list every kind of input that reaches the rule and test each, not only the reported one #1847 | `BUILD-LOOP.md` §7 |

## Lessons
- The parser gives the same node to a variable, a type, an annotation key and an enum label: the place decides, not the node.
