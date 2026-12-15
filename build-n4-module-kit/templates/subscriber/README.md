# templates/subscriber

A component that watches the components a view shows: it subscribes what is visible, unsubscribes what leaves the
view, and releases everything in `stopped()`. It never subscribes a whole tree by depth. There is no
`scaffold-module.sh --type` for it: copy the files into a module made with `--type library`, as § Use says. This README
is not copied. The guide side is `types/logic-authoring.md` § Subscribe / unsubscribe symmetry rule (its Size and
cost paragraphs).

## What is in the module

| File | Role |
|---|---|
| `BModuleAWatcher` | the adapter: one `Subscriber`, `show(BComponent[], cx)` and `hide(cx)` for the view, `stopped()` that releases all |
| `model/VisibleSet` | what is held now, the limit, and the difference between two views; no Baja import |
| `srcTest/.../model/VisibleSetTest` | its pure JUnit test: the first view, a scroll, the limit, `hideAll`, bad input |
| `module-include.xml`, `module.lexicon` | the type registration and its display name, to merge into the module's own |

## The rules it keeps

1. **Subscribe what is visible, at depth 0, in one batch.** `Subscriber.subscribe(BComponent[], depth, cx)` takes the
   components and a depth: zero is the component itself, one its children, two its grandchildren. A subscribed
   component is "an expensive state compared to just being loaded", so the set to subscribe is the rows on screen, not a
   parent at a depth that reaches every point under it. [CERT-doc]
   `niagara-help/versions/4.15.6.20/devguide-clean/remoteProgramming.txt:72`
   `[ev: code javax/baja/sys/Subscriber.java:215-220]`
2. **A bound, and a count of what the bound cut.** `VisibleSet(limit)` keeps at most `limit` components
   (`BModuleAWatcher.LIMIT`, 200); the rest of a longer view are not subscribed and `skipped()` says how many. Size the
   limit to what one screen can show. `[ev: issue #1559]`
3. **Every subscribe has its unsubscribe.** `show` releases what left the view, `hide` releases all, and
   `stopped()` releases all before `super.stopped()`. A subscriber nobody releases keeps its components subscribed; an
   enable-disable-enable then stacks a second one. `unsubscribeAll()` drops every component in the subscriber's list.
   `[ev: code javax/baja/sys/Subscriber.java:402-405]` `[ev: retro module-hardening-failure-modes-deltas Δ3]`
4. **The event handler is short.** `event()` runs on the thread that changed the slot, not on a thread of the
   module (`types/logic.md` § Which thread runs `changed()`): it counts and records, and slow work goes to a worker
   (`templates/background-worker`). The default mask is the property events; a `TypeSubscriber` is another thing
   (`types/logic-authoring.md` § Author-side SPIs). `[ev: corpus B1306 §1306.1 rows 1-2, 5]`
5. **One private lock** around the set and the subscribe calls that follow it, so two views reach the subscriber in
   the order they were computed. The event handler takes no lock of this class.

A component with a link while it runs counts as subscribed too, with no `Subscriber` at all
(`BComponent.java:408-414`): when a value only has to reach a slot, a `BLink` is the better tool and this template
is not needed. `[ev: code BComponent.java:408-414]`

## Use

1. `scaffold-module.sh <Mod> <out> --vendor <v> --type library`, then copy `ModuleA-rt/src` and `srcTest` over the
   module's `-rt` part and rename `ModuleA` to the module's name (the package, the type name, the logger name).
2. Merge the `<type>` row into the module's `module-include.xml` and the lexicon line into `module.lexicon`.
3. Call `watcher.show(rows, cx)` from the thread that learns the view changed (a servlet request, a BOX callback) and
   `watcher.hide(cx)` when the view closes.
4. Run `:slotomatic` before `:jar`: the class has no slot yet, so the AUTO region is absent.

## Test it

`toolbelt/run-pure-test.sh --all templates/subscriber/ModuleA-rt` runs `VisibleSetTest` (7 tests). The adapter needs
a station: with the component running, `show` two rows, change a slot of one and expect `events()` to rise by one;
`show` the other row only and change the first: the count stays; stop the component and look at the spy page of each
row for a registered Subscriber (`types/logic-authoring.md` § Subscribe / unsubscribe symmetry rule, the diagnosis
list). Not run here.

## Not covered

How many subscribed components a station carries before it slows down is not known (`types/logic-authoring.md`, gap
B1420-G2); the limit of 200 is a guess to replace with a measurement. `[ev: corpus B1420 §1420.7]`
