# 2026-10-27 native conditional layout addendum

The read-only native review in `conditional-operator-byte-source-review.json`
corrects two details relevant to the historical Crota bridge analysis. The
original file
`captures/rpcs3/analysis/20261006-crotas-end/bridge-poison-patterns-ak.json`
is preserved unchanged.

The per-predicate inversion control is record byte **0**, read by `00c0d8dc`,
with values 0 (direct result) and 1 (negation). The historical description's
“byte1” wording is superseded by that exact instruction. Both predicate rows
and their original bytes are frozen in the new receipt.

The conditional operator is a signed **byte** at definition offset `+8`.
`005dd100` passes definition `+4` to `00c0d92c`; `00c0d980` reads list `+4`.
The exporter previously read a big-endian word, which would represent native
mode bytes `01000000` as 16777216 rather than `any`. The correction reads the
byte and preserves the original tag and all branch/predicate content. The
neighboring three bytes have no established meaning; they are not asserted
to be padding. Empty predicate lists return true for both `all` and `any`.

The pristine and current boot ELF code windows match byte for byte. The focused
28-test encounter-graph suite passes, including one original-tag comparison
that changes only the native operator byte from 0 to 1. This is source and
decoder evidence, with no new runtime or visual acceptance.
