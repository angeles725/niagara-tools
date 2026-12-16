<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · inventory-anchors

**Session**: #1639 · class index parsing
**Delta count**: 0

## What happened
A complete `href` can survive inside an unfinished start tag or an HTML comment. Matching its text
kept the expected name digest even though the last class no longer had a usable link.

## Evidence
- Both fixtures exited 0 before the change. They now exit 3 with no report.
  [ev: go/internal/lint/rules/apiinventory/testdata/pages-anchor-incomplete.txt]
  [ev: go/internal/lint/rules/apiinventory/testdata/pages-anchor-comment.txt]
- The local 4.13, 4.14 and 4.15 catalogs retained the same name digests. No catalog was redistributed.
  [ev: go/internal/lint/rules/apiinventory/anchors.go]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Check the generated list's markup before using the digest. A matching substring is not an anchor.
