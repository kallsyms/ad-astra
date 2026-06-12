# 2026-06-11 Charm Package Name Resolver Notes

Context: investigated `https://github.com/MontagueM/Charm/tree/delta/EOF` for
hints on resolving Destiny package/investment item identifiers to names.

## Findings

- Cloned Charm `delta/EOF` into ignored scratch `.d1/charm-eof`.
- Charm's item inspection UI is package-backed, not a static screenshot:
  `Charm/API/ItemView.xaml.cs` builds the card from `_invItem.Name`,
  `_invItem.Type`, `_invItem.FlavorText`, stats, sockets, icons, and other
  investment data.
- Charm's D1 investment path builds `public_hash -> item_index -> InventoryItem`
  in `Investment.GetInventoryItemDict()`, then resolves names with
  `GetItemName()` via an item-index-aligned string-row map and
  `StringIndexReference`.
- Charm's D1 constants are Rise of Iron-oriented. The same schema/class refs
  identify these Taken King equivalents in the local RPCS3 package set:
  - `0x80a58051`, ref/class `0x80801933`: 3181-entry public/API hash to
    investment item tag table.
  - `0x80a5801a`, ref/class `0x808034c7`: 3181-entry item-index-aligned
    string-row table.
  - `0x80803484`: per-item string rows.
- Known mappings through the TTK tables:
  - Marshal-A: public hash `0x6873ae9c`, index `2008`, item definition
    `0x80a5dbb0`, string row `0x80a5d2d6`.
  - Gjallarhorn: public hash `0x4bf4be3f`, index `2075`, item definition
    `0x80a5dbf3`, string row `0x80a5ceac`.
  - Khvostov 7G-02: public hash `0x1cba8a98`, index `3159`, item definition
    `0x80a5e02f`, string row `0x80a5d2cd`.
- QuickTag localized-string scans confirm the string rows contain the expected
  names. Exact name disambiguation requires the localized string container/bank
  discriminator because D1 reuses string hashes across many item-string
  containers:
  - Marshal-A container `0x80a584fc`.
  - Gjallarhorn container `0x80a58492`.
  - Khvostov container `0x80a584fe`.
- This solves package-side `public/API hash -> item name/type/flavor` once the
  public hash or item index is known. It does not solve the separate BAP compact
  kind problem. The unresolved step remains mapping package/public identity to
  the correct `ps3_globals_0154_0.pkg` runtime resource entity `0x80aaNNNN`,
  whose low 16 bits are the BAP compact kind.

## Scratch Artifacts

- `.d1/charm-eof`: local Charm clone.
- `.d1/charm-analysis`: extracted package rows.
- `.d1/quicktag-src/crates/scanner/examples/resolve_string_hash.rs`: ignored
  scratch helper added to print localized string container hits for selected
  hashes.

Important extracted rows:

- `.d1/charm-analysis/80a58051_ref-80801933_type-10_subtype-00.bin`
- `.d1/charm-analysis/80a5801a_ref-808034c7_type-10_subtype-00.bin`
- `.d1/charm-analysis/80a5d2cd_ref-80803484_type-10_subtype-00.bin`
- `.d1/charm-analysis/80a5d2d6_ref-80803484_type-10_subtype-00.bin`
- `.d1/charm-analysis/80a5ceac_ref-80803484_type-10_subtype-00.bin`

Representative command shapes:

```sh
docker run --rm --platform linux/amd64 \
  -v /Users/nickgregory/dev/d1/.d1/tiger-pkg:/work \
  -v /Users/nickgregory/Library/Application\ Support/rpcs3/dev_hdd0/game/BLUS31181/USRDIR/packages:/packages:ro \
  -v /Users/nickgregory/dev/d1/.d1/charm-analysis:/out \
  -w /work/target-linux-amd64/debug/examples \
  d1-tiger-pkg-amd64 \
  ./tag_meta /packages 80a5801a -v d1_ttk -p ps3 --extract-dir /out
```

```sh
docker run --rm --platform linux/amd64 \
  -e CARGO_TARGET_DIR=/quicktag/target-linux-amd64 \
  -v /Users/nickgregory/dev/d1/.d1/quicktag-src:/quicktag \
  -v /Users/nickgregory/dev/d1/.d1/tiger-pkg:/tiger-pkg \
  -v /Users/nickgregory/Library/Application\ Support/rpcs3/dev_hdd0/game/BLUS31181/USRDIR/packages:/packages:ro \
  -w /quicktag \
  d1-tiger-pkg-amd64 \
  bash -lc 'cargo build -p quicktag-scanner --example resolve_string_hash && cd target-linux-amd64/debug/examples && ./resolve_string_hash /packages 57cd8ab5 4cf4d660'
```
