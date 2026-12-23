### Fixed — page checks no longer miss server data and scripts in common JavaScript forms (#1809)

- `rc-scan` no longer takes a name declared by destructuring, a rest parameter, a method or a `catch` for an outer
  literal of the same name. A spread, shorthand, method or computed key in an object makes the fields it can replace
  unknown, and a destructuring or `for-of` target counts as a write.
- `rc-scan` follows every `<script>` and `<style>` tag of a line, so a block over 300 lines that opens or closes beside
  another tag is reported, and the lines after it get the right CSS or JavaScript context.
- `bog-audit` reads `<a n="..." f="..."></a>` as the same saved action override as `<a n="..." f="..."/>`.
- `frontend-budget`: an `XMLHttpRequest` that is aborted or times out fires `readystatechange`, `abort` or `timeout`,
  then `loadend`, as in a browser, and `abort()` after the load fires nothing.
