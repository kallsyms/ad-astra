# Quests, Cutscenes, Inventory New State, And Tower NPC State

This is the active deliverables tracker for the next Destiny 1 private-server
RE pass. Keep final claims concise here and put chronological run details in a
dated `progress_logs/` entry.

## Scope Inputs

- Primary quest/inventory/NPC capture:
  `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`
- Primary quest/inventory/NPC run log:
  `captures/ps3/traffic/20260616-161919/LOG`
- Moon-unlocked comparison capture:
  `captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl`
- Current Tower/selected-inventory replay baseline:
  `tower-solo-gold`

## Quest Deliverables

- [x] Identify which `0x7b` selected-character/account rows denote active
  quests.
- [x] Decode or structurally isolate the active-quest IDs, step IDs, objective
  counters, and completion state enough to compare Tower, Moon-unlocked, and
  quest-progress captures.
- [x] Map observed active quest runtime IDs from durable captures to readable
  Quest UI labels and package-backed objective rows.
- [x] Map readable `The Black Garden` package rows from local `.pkg` content
  without treating package raw kinds as active runtime selectors.
- [ ] Resolve the package-to-active materialization bridge for `The Black
  Garden`: runtime compact kind, tail selector, selected slot/key, and
  metadata shape.
- [ ] Demonstrate adding `The Black Garden` as an active quest in the character
  load snapshot without breaking character select, orbit, or the Quest UI.
- [x] Add a deterministic RPCS3 input script that starts from character select,
  selects the character, presses Start, and pages with L1 to the Quest view.
- [x] Demonstrate a server-driven quest progression notification for an active
  quest while in orbit.
- [ ] Demonstrate advancing `The Black Garden` to its second step via a live
  server push, and capture before/after screenshots plus the exact emitted
  packet row.

## Cutscene Deliverables

- [x] Correlate `LOG` timestamps around cutscene/fly-in events with nearby BAP,
  Demonware, HTTP, and UDP packets.
- [x] Decide whether each tested cutscene is explicitly packet-triggered,
  selected by client state/quest progress, or caused by activity
  launch/destination metadata.
- [x] Build at least one replay/injection experiment for an arbitrary cutscene
  trigger, targeting the Moon fly-in cutscene first if the capture evidence
  supports it.
- [x] Record the minimum packet/state set needed to trigger the cutscene, or a
  negative result showing the packet-only trigger hypothesis fails.

## Inventory New/Shimmer Deliverables

- [ ] Identify the row and field that mark an inventory item as new/shimmering.
- [x] Use `captures/ps3/traffic/20260616-161919` to diff item rows before
  created items are equipped/applied and after the later full snapshot. Result:
  created-then-equipped controls keep `entry.2 = 1`; only `entry.3` moves, and
  the Sterling-created rows are not later targeted in this capture.
- [x] Map the client-generated request emitted by equip/apply for created items
  in this capture. Result: every key-bearing client hit is
  `0x0193 <runtime-key> 00`; no separate hover/inspect-only seen packet and no
  post-Sterling key-bearing clear request appears in this capture.
- [x] Reuse or add an RPCS3 input script that reaches the loadout page used for
  item-name/id mapping and can hover target inventory slots deterministically.
- [ ] Demonstrate server-side control by toggling the new/shimmer state for a
  known item and capturing the UI difference.

## Tower NPC State Deliverables

- [x] Analyze Tower load and the Xander interaction around the run-log timestamp
  `2026-06-16 17:13:12` in
  `captures/ps3/traffic/20260616-161919`.
- [x] Identify which selected-account or resource rows mark an NPC as having an
  available quest, bounty, reward, or interaction affordance.
- [x] Determine whether the Xander quest marker is part of the selected-character
  inventory/progression snapshot, the activity selected-account stream, or a
  vendor-specific response after interaction.
- [x] Demonstrate server-side control of an active talk-to-NPC quest objective
  and capture its visible Tower world-marker effect.
- [ ] Demonstrate server-side control of the separate vendor/new-quest offer
  notification path represented by Xander.

### Pre-Accept Quest Offers

Confirmed for the captured Xander offer: this is a separate vendor/world-state
path, not an invisible active-quest "step 0" in the character's quest log.
Before acceptance, the selected-character updates contain no Xander quest
runtime row or selected quest reference. The activity selected-account stream
instead reaches a final `0x09 kind=0x05` `sensor_auth_update` state (frame
`79684`), after which the client emits the unique `0x08 kind=0x15` offer
selector and the server returns a `0x09 kind=0x0b` offer materializer (frame
`79696`). Only the later generated `0x0388` accept action creates the real
selected-character quest row/reference: kind `0x972c`, runtime key
`0x60000019d5b18973`, selected slot `282`, at frame `83595`/context `697`.

Therefore pre-accept "vendor has a quest" state and post-accept active quest
state are distinct server projections. The exact reusable field that turns on
the visible overhead offer marker is still unresolved; Xander's full
selected-account offer branch is identified, but has not yet been reduced to a
generic one-bit marker or reproduced as an isolated live toggle.

## Open Proof Boundaries

- Black Garden package readability is strong, but active runtime identity is
  still unsolved. `0x80a616cb/ref=0x80803484` resolves to title hash
  `0x8639835c = The Black Garden`, and `0x80aa94b7/ref=0x80801b4c` remains the
  best package-local `0x01da` support lead. However `0x94b7` has zero durable
  selected refs/runtime rows, direct `0x94b7` pushes rendered non-Black-Garden
  cards, and observed active quest runtime rows calibrate through flat
  `0x80801b37` parent bands. Current curated row extracts do not bridge
  readable Black Garden rows to that active band; the older graph bridge only
  reappears when ignored non-durable bridge extracts are included, and it is
  still broad support-neighborhood evidence. Do not check the add/progression
  boxes until a new durable package materialization bridge or active Black
  Garden capture supplies the emitted selected/runtime tuple.
  A full local graph can bridge `0x80aa94b7` into the active support band only
  in undirected mode through rows such as `0x80aac83d` and `0x80aad7e5/e6`;
  directed reachability remains zero through depth `8`, and the curated
  `.d1/quest-analysis` graph has zero undirected active-target paths through
  the same depth. Those connector rows are broad support-neighborhood rows
  (`0x80aac83d` appears in 83 local row files; `0x80aad7e5/e6` in 42 each),
  not specific Black Garden materializers. A parent-record control rerun also
  shows the
  `0x80aa94a3/ref=0x80801ab5` record words for `0x94b7` do not appear in
  durable runtime bodies or selected metadata; same-parent controls `0x954b`
  and `0x954f` have observed runtime/selected rows, but their record words do
  not materialize directly either. A compact support-column comparison now
  shows `0x94b7` shares the two-part support-row class with observed high-slot
  row `0x98f3` (`w04=2`, `w2c=0x206`), but it diverges in family/child refs
  (`w0c=w70=0x01da`, `w60=0x80aa94d1`, `w64=0x80aa94d2`) and still lacks
  `0x80aa9895` flat-parent membership plus selected/runtime observations. The
  active `0x80aa9895/ref=0x80801b37` band now has a direct anchor check: its
  81 children are all family `0x0118` or `0x0242`, with zero `0x01da`
  children and zero hits for Black Garden definition/display tags or
  title/description hashes. The broader all-active-parent scan is also
  negative: across 50 extracted `0x80801b37` parent rows, 57 flat runs, and
  2,997 joined support children, zero children carry fixed Black Garden family
  `0x01da` and zero children carry the current Black Garden
  title/definition/hash anchors. A full `0x98a5..0x98ff` support-range join
  now prints unobserved active-parent siblings as well as observed rows:
  `0x98a5..0x98da` are uniform `0x0118` support rows, `0x98db..0x98f5`
  are uniform `0x0242` two-part rows with the same derived tail candidate
  `0x1d8b`, and only `0x98f3` has selected/runtime observations in that
  high-slot band. Exact scans of those support rows find no Black Garden
  family `0x01da`, title hash `0x8639835c`, display row `0x80a616cb`, or
  definition-index low word `0x1d4c`. A rendered-control graph check also failed
  to recover known package-to-active mappings such as
  `The Last Array -> 0x98ba`, `Complete a Bounty -> 0x972c`, and
  `The Dark Beyond -> 0x9887`; therefore the package-row graph negative is a
  proof boundary, not a materialization oracle. A follow-up package-wide CSV
  join found a tempting low-word collision at `0x9309`: package row
  `0x80d09309` has a `0x01da` family hit, while active-parent child
  `0x80aa9309` shares only the low word.
  The actual `0x80aa9309` support row has family `0x00de`, length `0x15e`, no
  tail candidate, zero selected/runtime observations, and no parent group
  containing observed active quest controls. Treat low-word-only package/active
  co-occurrence as unsafe.
  Runtime-template grouping adds one narrower caveat to the live negatives:
  most observed quest-like rows share the same normalized 155-byte template,
  but captured `0x9887/0x1974` carries secondary selector halfwords
  `0x197c,0x1984,0x198c,0x1994,0x199b` after the primary tail, and
  `0x98b7/0x1b4c` carries secondary halfword `0x1b53`. The current diagnostic
  push can now probe those adjacent selector-run bytes with `tail-run=...`,
  but no live `tail-run` probe has demonstrated Black Garden, and no open
  quest box should be checked from this capability alone.
  A structured selector/package correlation pass now keeps that caveat from
  becoming a false bridge: across `captures/ps3/traffic`, Black Garden
  candidate selector values `0x188f` and `0x1d4a..0x1d4c` have package hits
  but zero runtime selector uses, while the observed `0x9887` secondary
  selector run `0x1974,0x197c,0x1984,0x198c,0x1994,0x199b` has runtime uses
  but zero structured package hits in the current row extracts. Exact u16
  package/index co-occurrence is therefore not a materialization bridge.
- Inventory new/shimmer state remains unidentified. The corpus has no
  suspicious key-bearing hover/seen clear request; all key-bearing item actions
  are `0x0193 <runtime-key> 00` equip/apply movements. Created-then-equipped
  controls keep selected-reference `entry.2 = 1`, runtime item bodies are
  unchanged in later snapshots, and the `meta=1,109,- -> 1,109,0` and
  `meta=-,109,-` live selected-reference follow-up probes did not show a
  visible fifth-tile-only shimmer change. Local acquisition
  hover/meta3 runlogs also show the added `YELLOW CHROMA` stack appearing and
  remaining hoverable without any generated `0x0193`/`0x0194` or key-bearing
  seen-clear request; the repeated `0x02be` refresh bodies changed only tiny
  generic bytes and carried no item key, compact kind, or item name. A refreshed
  ignored local scan now covers 507 decrypted runlog JSONLs and still finds
  zero item-family generated requests
  (`0x0192/0x0193/0x0194/0x0195/0x0196/0x0388/0x0389/0x0709`) and zero later
  key hits for local created selected rows. Static
  `cui::c_investment_item_widget` analysis now
  identifies a client-local presentation/update path at `0x007d70a8`, a
  two-bit flag helper at `0x00470554`, and an item-id keyed deferred
  status/cache update path through `0x007d7358 -> 0x0046ff4c`, but no
  server-controlled selected-reference field or `0x0eb6ac38` runtime-row bit.
  The static helper path now pins the status enum to an item/status object byte
  at `+0x50d0`, and the two presentation flag bits to local/global UI
  predicates, including global selector/hash `0x01ad5da4`. The reusable
  analyzer now also pins all five direct `0x00470554` flag-helper callers:
  they project the helper bits into object bytes `+0x8b/+0x8c`, render
  resource selection, the main investment item widget display path, or local
  object halfword flags `+0x5c`, not a generated request builder. The same
  analyzer separates all 19 executable low-16-bit `0x50d0` hits from the 12
  actual memory uses (`lbz=5`, `lwz=3`, `stw=3`, `stb=1`), and the only direct
  byte store is still `0x00c44700`, which writes constant enum `5` in a local
  status aggregation path. That path also increments local `+0x50cc/+0x50d4`
  counters, checks local progress/search branches, writes enum `5` only when
  the local match/progress flag is clear, copies the enum into an event byte,
  and calls `0x00c4fdc4`; another local comparison path checks enum `4`. This
  is still not a BAP row-field write, and `0x0046ff4c` is not a proven
  seen-clear mutator. A focused `0x0193` action-response audit also keeps the
  known equip/apply path from becoming a seen-clear bridge: across all durable
  captures, 17 observed `0x0193` responses include p0 `0x30d274d2` deltas and
  zero `0x0eb6ac38` runtime item children; none of the p0 bodies contain the
  compact item kind, and the June 16 created gear controls do not carry their
  full target keys in p0. Their p4 selected updates are metadata-only
  equipment/container movement rows such as `slot44:-,1,-` and `slot85:-,5,-`.
  A widened scanner pass using all `0x0eb6ac38` runtime payload lengths and
  kind range `0x8000..0xffff` increases the June 16 selected runtime row set
  from 22 to 38 and the durable corpus set from 24 to 41, mostly adding
  quest/progression rows, but the packet result is unchanged: all later
  key-bearing client hits are ordinary `0x0193 <runtime-key> 00`, durable
  `0x0194/0x0389/0x0709` remain zero, and 507 ignored local runlog JSONLs have
  zero item-family generated requests or later key hits.
  A checkable proof now needs either a capture with a true newly acquired item
  hover/inspect event or a live server toggle that visibly changes one known
  item's new affordance.
- Xander/NPC state has a strong selected-account offer-path signature but no
  visible toggle. The final pre-selector row is frame `79684`, selected-account
  `0x09` kind `0x05` len `62`, followed 25.2 ms later by the unique
  `0x15/c802` selector. Replaying strict/broad/suffix/chunked row windows and
  scalar mutations was packet-admitted but did not make the client select the
  Xander branch. Static descriptor work shows `body+0x24 = 0x20000082` selects
  an `actions` descriptor whose metadata names `actions@0x3c`,
  `targetPlatform@0x48`, and `vectorConversion@0x54`; the custom routine at
  `0x00e3e54c` builds a generated byte/u16/u16 action-vector tuple for span
  `0x1f4` and compares it through helper `0x00e3e318` rather than copying a
  wire field directly. That helper consumes decoded action-object state, while
  the bytes after the selected-account `body+0x24` selector are still packed
  wire bytes. A focused rerun shows the `0xc802` branch tail is unique across
  durable captures and follows only the third pre-Xander `0x20000082` row:
  the three rows step through `w28=0x42100000/0x82100000/0xc2100000`,
  `w2c=0x20ba0575/0x20ca0575/0x20da0575`, and tails
  `0x344d0/0x34670/0x347e0`; the first two are followed by ordinary `0x0f`
  polls, and the final row is followed 25.2 ms later by `0x15/c802`. The
  packed-wire decoder shows the same ramp as `wire_b0_hi2=1/2/3` and
  `wire_b2d_hi=0xb/0xc/0xd`, with the final after-selector payload
  `c210000020da0575fc810800000000029418000347e0`. Prior live field
  mutations copied those raw final payload words into admitted rows and still
  failed to produce a visible Xander branch, so the open proof needs decoded
  backing state rather than another raw selected-account suffix copy.
  A corrected captured-spacing live run now makes the three-row replay
  boundary explicit. The earlier `post-id-0x08-from-40` attempt was invalid
  because the selected-account stream ended at context `35` before any push
  fired. The rerun with `post-id-0x08-from-27` and
  `--bap-push-delays 2903ms,2200ms` sent all three token-rewritten rows on the
  activity selected-account stream at contexts `25..27`, but the client did
  not emit the decoded Xander `0x15/c802` selector; it continued to the
  ordinary short kind-`0x15` body `000000`/trailer `00ee0000` and ended at
  `porpoise`. This is a valid negative for captured-spacing replay of the
  three pre-selector rows, not a visible NPC-toggle proof. A checkable proof
  now needs a no-peer Xander comparator or decoded/injected backing
  `actions.vectorConversion`/vector state rather than another unchanged
  row-window replay. The durable selected-account corpus has one ordinary
  `body+0x24` companion hit for `0x2a4`
  (`copy_action_vectorConversion_then_dispatch`) but no wire hits for
  `0x1a8`, `0x1d2`, or `0x2f8`. A branch-outcome summary now makes the same
  boundary stricter: the three `raw=0x20000082` rows split into two ordinary
  `0x0f` polls and one final `0x15/c802` Xander selector, while
  `raw=0x00000082` and `raw=0x000022a4` both lead to ordinary `0x0f` polls
  and post-accept `raw=0x2000008a` leads to a `0x12` report. This keeps
  `0x2a4` as a selector-encoding control, not a visible NPC-toggle proof. A
  concise same-family materializer diff now shows the following Xander `0x0b`
  row is also second-layer evidence: frame
  `79696` changes the family `0x05401d16/0x40aff800` header to
  `w10=0x00000640/w14=0x10000000/w1c=0x00082280`, while ordinary same-family
  controls use `0x620/0x4a000000/0x60000000`; the long shared body aligns only
  after a `focus+0x61` to `control+0x80` shift. This materializer is reached
  after the client has already chosen `0x15/c802`, so it is not a passive
  Tower-load marker or visible NPC-toggle proof. A post-revert live-surface
  audit confirmed the current branch has only narrow diagnostic modes plus raw
  push plumbing; the broad exploratory mutation hook is not available. The
  static `actions.vectorConversion` helper cluster is now reproducible with
  `tools/analyze_selected_account_state_rows.py --dump-vectorconversion-static`:
  it prints the tuple init/set/copy/compare helpers and the descriptor-table
  entries `0x82`, `0x83`, `0x1a8`, `0x1d2`, `0x2a4`, and `0x2f8`.
  Broad helper caller counts keep those routines as backing-state machinery,
  not standalone NPC marker bits. The orbit-to-Tower flow was retuned with the
  extra final launch-button nudge and dry-runs cleanly, but it still needs a
  live screenshot-verified pass before being used as Tower-launch proof. A
  clean-main no-peer comparator run on June 19 reached Tower launch and opened
  the activity BAP connection, but activity selected-account replay disconnected
  at context `12` and the client showed `porpoise`, so it is a clean negative
  for the reverted server surface rather than a no-peer Xander proof. A second
  clean-main run with `tower-20260605-flags` reached the Tower launch button
  via manual remote-pad input, but never emitted `application-wrapper` or opened
  activity BAP; it deferred a post-launch `0xab` at context `175` and also
  ended in `porpoise`.
- The active-objective marker is a separate, now-proven path. A fresh
  `tower-solo-gold` run with only `FRUIT OF THE GARDEN / Talk to Ikora`
  (`public_hash=0xaaf54adb`, active kind `0x98e5`, tail `0x1d8b`) added at
  selected-character slot `280` loaded the Tower with a marker nearly straight
  ahead. Its ordinary phase is the same green used by vendor icons; the
  quest-specific proof is that the same marker visibly strobes to purple. The
  green phase is preserved at:
  `captures/rpcs3/quests/20260726-ikora-step10/talk-to-ikora-green-marker.png`.
  A fresh 2026-07-27 rerun from a clean RPCS3/server start, again with only
  this Ikora row present before login, visually confirmed the green-to-purple
  strobe. Therefore the active selected-character talk-to-NPC quest step is
  sufficient for this Tower quest indicator. This does not solve the separate
  selected-account/vendor path that offers a brand-new quest.

## Current Status

- 2026-07-31: Reef availability is persisted outside the visible active quest
  log. The exact clean-login `0x98e6` row and complete selected slots
  `278..284` were insufficient on the Tower baseline, and reverting those rows
  on the full Reef snapshot did not remove Reef. Live bisection instead
  isolates old diagnostic entry `57`, actual source slot `62`, in
  selected-character child `0xeb4b8439/0x200000000ef35ec8`: Tower/Moon encode
  `3`, while Venus and both Reef-positive snapshots encode `7`. On the
  20,416-byte layout this is body
  bit `0x1c18b` (byte `0x3831`, mask `0x10`). That single-bit Tower mutation is
  sufficient to expose selectable Venus and Reef, and reverting the same bit
  on the complete 2026-07-31 Reef snapshot is sufficient to remove both while
  leaving the other captured state intact. The shorter 20,338-byte layout
  shifts the aligned field to bit `0x1bf1b` (byte `0x37e3`). The annotated
  Fruit-of-the-Garden `0x98e1 -> 0x98e2` transition may be when retail updates
  this hidden field, but timing does not prove causation. Also, the historically
  named `reef_20260730_preunlock` fixture is Reef-positive when replayed and is
  not a valid negative control. See
  `progress_logs/2026-07-31-reef-destination-unlock.md` and
  `captures/rpcs3/destinations/20260731-reef-unlock/`.
- 2026-07-31: the residual status run contains exactly `2048` source slots.
  The true long-layout source-slot-zero bit is `0x1c0d1`; the old code anchor
  starts 15 bits late at source slot `5`. Mars is controlled by old diagnostic
  entry `65`, actual source slot `70`: on the 20,416-byte layout it starts at
  bit `0x1c1a3` (byte `0x3834`, mask `0x10`), and live `3 <-> 7` A/B proves it
  sufficient and necessary for the Mars reveal and selectable Meridian Bay.
  Active source slot `70` maps to flag `0xc08af40b`, runtime ID `0x00b9`, used
  by a Director compound expression. The former all-668 Dreadnaught conclusion
  covered actual slots `5..672`, while the later mode named entry `879` changed
  actual slot `884`; neither tested Dreadnaught source slot `879`. A corrected
  retry then set actual slot `879=7` at bit `0x1cb1e`; the Director still showed
  only Earth+Tower, proving that slot insufficient by itself.
- 2026-07-27: a clean Ikora-only rerun visually confirmed that the centered
  marker strobes from ordinary vendor green to purple. The purple phase is the
  decisive quest-state signal; green alone is not. This confirms that the
  selected-character `Talk to Ikora` step controls Ikora's Tower quest
  indicator.
- 2026-07-26: a combined seven-row late/finale quest projection reached the
  client but unlocked no destinations beyond Earth+Tower, confirming that
  quest-row presence alone is not the Director unlock mechanism. Specific gate
  steps and coherent support state control availability. In a separate
  Ikora-only run, `Talk to Ikora` (`0x98e5`) produced the centered green phase
  later confirmed to strobe purple. Treat this as an active
  quest-objective/turn-in marker, not proof of a generic vendor "new quest
  available" offer. See
  `progress_logs/2026-07-26-destination-terminal-quests-ikora-marker.md`.
- 2026-06-24 RESOLVED (authoritative, via live merged kind table + Bungie D1
  manifest): the character-load quest steps decode to public hashes and names
  end-to-end. Live merged kind table (RPCS3 `DAT_01a208b8`, count `0x199d`,
  covers `0x98xx`) -> public hash -> Bungie D1 `InventoryItem`. June 16 names:
  `0x975b`=Retrieve Your Ship, `0x9773`=Early Days, `0x972c`=Complete a Bounty,
  `0x9775`=Front Lines, `0x97c2`=Slay Enemies, `0x9887`=A Lay of the Land,
  `0x98b5`=Restoration, `0x98ba`=The Last Array, `0x98c1`=The Dark Beyond,
  `0x98f3`=Staking a Claim. This CORRECTS several older empirical support-row
  labels below (`0x9775`/`0x9887`/`0x98b5`/`0x98c1` were scrambled), and
  DEFINITIVELY REFUTES `0x98f3` as Black Garden — it is a Crucible "Staking a
  Claim" step. Session-start active steps were Retrieve Your Ship + Early Days
  (matches the LOG: talk to Amanda / claim ship). See
  `.d1/quest-analysis/june16-quest-RESOLVED-names-20260624.md` and
  `progress_logs/2026-06-24-quest-character-load-encoding.md`.
- 2026-06-24/25 correction (supersedes the "active quest kinds are absent from
  `0x80a5f178`" framing below): active quests are encoded on character load as
  quest-step *inventory items*, resolved through the same investment kind-table
  mechanism as weapons/armor. The character-load `0x7b` context-2 push carries
  the selected-character summary `0xeb4b8439` whose `root.0.3.1` sparse array
  holds one `(compact kind, runtime key, metadata)` entry per active quest
  (slots 278..284 post-playthrough), plus one 155-byte `0x0eb6ac38` runtime row
  per quest keyed by the same runtime key (`root.3`=compact kind, trailing tail
  selector + counters = step/objective state). Quest rows are separable from
  gear by tail selector: gear carries sentinel `tail16=0xfffb`, quest steps a
  real tail. The compact kind is `decoded_index | 0x8000`. The authoritative
  package row is `0x80a5f241` in `ps3_investment_globals_012f_4`; it has
  `0x199d` entries and is byte-identical to the complete live RSP dump
  `.d1/runlogs/quest-kind-live-table-20260625/kind_table_live_after_inventory_rsp.bin`.
  The old `0x80a5f178` row in `ps3_investment_globals_012f_5` is a stale
  `0x187e` table. Known June 16 quests appear shifted only when comparing wire
  indices to that stale row; in active `0x80a5f241` they are already at the
  observed wire indices.
  Static PPC disassembly pins the consumer path: manager accessor `0x001d0b68`
  resolves manager root `+0x144` (`0x80a5f241` in extracted
  `0x80a58000/ref=0x8106014c`), caches the body at `DAT_01a208b8`, and returns
  `cache+4`; compact-kind resolver `0x001cca50` then bounds-checks the decoded
  kind and indexes that returned table directly.
  The active table's third word is a package-manager handle, not a latest-only
  `tag_meta` verdict; e.g. wire `0x972c` resolves to
  `(0x62c1fca6, 0, 0x80a62e14)` live while the static package tuple for that
  public hash is at stale `0x80a5f178` package idx `0x1619` with third word
  `0x80a6275e`. Handles such as `0x80a62e14` and
  `0x80a631d4..0x80a631e3` are beyond the latest
  `ps3_investment_globals_0131_5` entry count, but resolve in lower patch
  variants (`_0131_2`, `_0131_3`, `_0131_4`). Static `tag_meta` misses them
  because tiger-pkg keeps one latest package vector per pkg id.
  `0x80a5e1ec` is not the second kind table for these quests; the older
  high-index-kind-table interpretation was a package-order vs wire-order
  mix-up. Readable step names come from
  `0x80803484` display rows (e.g. `0x80a615e1`=Restoration,
  `0x80a615e4`=The Last Array, `0x80a61604`=The Dark Beyond); the def-row ->
  display-row link is by public hash (FNV), not a tag pointer, so QuickTag's
  graph does not bridge compact kind -> name. Name resolution needs the def
  row's raw bytes or a Bungie D1 manifest lookup of the public hash. "The Last
  Array" is `0x98ba` (a post-playthrough step, not session-start), and
  "The Warmind" has no quest-step display row (mission/destination name only).
  See `progress_logs/2026-06-24-quest-character-load-encoding.md` and
  `progress_logs/2026-06-25-quest-kind-table-runtime-reindex-re.md`.
- 2026-06-25 packet identity: the June 16 "quest step updated" state mutation
  is a server-to-client p4 `0x7b` resource-list bundle. It is often produced in
  response to generated request token `0x0388`, but not exclusively:
  activity/server-driven frames such as `0x98c0` at frame `46570` and
  `0x98c1` at frame `61594` use the same p4 bundle without a main-BAP
  generated request. The bundle replaces the quest step as an inventory-like
  runtime object: tombstone the old
  `0x0eb6ac38` quest row when advancing an existing step, create a new
  155-byte `0x0eb6ac38` row with the new compact kind, and update
  selected-character `0xeb4b8439.root.0.3.1[slot]` to point at the new
  `(kind, runtime key, metadata)`. The optional `0x60000019d42416a9`
  child was historically labeled an objective/counter row. The current
  source-qualified identity is the owned Striker subclass item: `0x0321`
  purchases a talent node, not a quest objective. Request54811 / response54813
  proves node20 acquired0→1 and ability-slot1 assignment, without a quest-step
  replacement. See
  `captures/ps3/analysis/20261014-story-quest-progression-base-dark-howl/talent-node-upgrade-contract.json`
  for the corrected identity and native request layout, and
  `progress_logs/2026-06-25-quest-step-update-packet.md`.
  Its original free-Super prerequisite interpretation used the property header
  eight bytes before activation; the corrected required grenade/jump sets are
  in `captures/ps3/analysis/20261014-talent-upgrade-prerequisite-correction/source-contract.json`.
- Tracker seeded and first capture pass complete.
- Added deterministic Quest-page verification flow:
  `tools/input_examples/select_titan_quests_page.yml`.
- Reused the existing deterministic inventory/loadout verification flow:
  `tools/input_examples/select_titan_inventory_primary.yml`; dry-run parsing
  succeeds and the flow reaches the primary-slot hover/open screenshots.
- Added parameterized live probe mode
  `inventory-acquisition-selected-diagnostic?meta=a,b,c` for the Sterling
  acquisition selected-reference follow-up. It can test first/second/third
  metadata-field variants after the known visible `YELLOW CHROMA` insertion,
  but it is not a completed shimmer proof until a variant produces an isolated
  before/after UI difference.
- Fixed-cert RPCS3 server runs should use
  `.d1/certs/capture-local/signon-wildcard.crt` and `.key` through
  `tools/ps3_custom_server_capture.py --server-cert/--server-key`; the wrapper
  generated leaf path reproduced TLS trust failures, while the fixed cert path
  reached SignOn, content manifest fetch, and BAP. The valid isolated run is
  `.d1/runlogs/inventory-selected-meta0-clear-strongorbit-20260619/`: it held
  the Materials inventory at `4/20` before trigger, sent the accepted
  acquisition push at keepalive `45` (`sha=535f8881af86025d`) to reach `5/20`,
  then sent the selected-only `meta=-,109,-` follow-up 35 seconds later
  (`sha=8a7e242b0faf7f71`). The post-follow-up screenshot is visually stable,
  so this is a negative for that metadata tuple as a visible shimmer/seen
  clear. Earlier fixed-cert runs either reached the inventory page after both
  pushes or froze on character select before the trigger, so they remain
  invalid as before/after shimmer proofs.
- Added array-wrapper decoding to `tools/decode_bap_schema_bits.py`, which
  decodes the selected-character `root.0.3.1` reference array instead of
  relying only on raw bit scans.
- Added a minimal Go encoder/frame helper for selected-character
  `root.0.3.1` deltas in `internal/bap/selected_refs.go`; this is unit-tested
  but not yet wired to a live server flag or capture run.
- Added a narrow, disabled-by-default server push mode
  `-bap-push-mode black-garden-quest-diagnostic`. It emits a p4
  resource-list bundle with the candidate Black Garden runtime row and
  selected-character reference, using the live connection's next p4 sequence.
  This makes the add-quest hypothesis runnable without restoring the reverted
  broad mutation patch.
- The same diagnostic mode now accepts an opt-in runtime selector run override:
  `tail-run=0x188f,0x1d4a,0x1d4b,0x1d4c` writes the contiguous halfword run
  starting at runtime body offset `0x6b`, while leaving the default packet
  unchanged. This is only a live-probe surface for captured rows that differ
  after the primary tail, not a solved Black Garden tuple.
- Live follow-up runs with the parameterized diagnostic mode prove the two
  narrow identity variants are negative. Both
  `.d1/runlogs/black-garden-meta0-20260618-continue1/` and
  `.d1/runlogs/black-garden-tail188b-meta0-20260618-continue1/` admitted a
  third Quest card without disconnecting, but the card still rendered
  `Gloves of the Jade Rabbit`, not `The Black Garden`.
- Static follow-up confirms those live negatives are not caused by an
  arbitrary missed field in the common 155-byte runtime template. Captured
  `0x98f3/0x1d8b` and live `0x94b7/0x188f`/`0x188b` rows normalize to the
  same runtime body after key, compact kind, and tail are zeroed. The observed
  `0x98f3` selected-reference metadata is exactly the tested
  `1,93,-` sparse shape and `1,93,0` full-snapshot shape. The remaining
  candidate gaps are the real Black Garden compact kind/tail, surrounding
  selected-reference cluster/history state, or an active Black Garden capture.
- Added `tools/audit_black_garden_bridge.py` as the one-command current proof
  boundary for the Black Garden bridge. Against 22 durable decrypted captures,
  it shows readable Black Garden display/definition rows and package raw kinds
  `0x8bf7/0x8c09/0x9016/0x9270..0x9272/0x92c6..0x92c8` have zero
  selected/runtime observations; support lead `0x94b7` has
  `0x80aa94b7/ref=0x80801b4c`, family `0x01da`, and tail candidate `0x188f`
  but still zero selected/runtime observations; observed active controls keep
  selected refs, runtime rows, tails, and active-parent evidence. The audit now
  also prints the active `0x80aa9895` band plus an all-`0x80801b37`
  active-parent family scan. The focused band and the 50-parent broader scan
  both have zero Black Garden family/title/definition/hash anchors. This is a
  reproducible negative boundary, not a completed materialization bridge.
- Current active quest/runtime map from durable captures:
  `0x98b5` is `Nothing Left but the Fall` progression row
  (`slot278`, tail `0x1b3b`); `0x98ba` is `Nothing Left but the Fall` /
  `The Last Array` (`slot278`, tail `0x1b6b`); `0x98c1` is
  `Legend of the Titan` / `Front Lines` (`slot280`, tail `0x1ba3`);
  `0x98f3` is an observed high-slot quest-like row (`slot283`, tail
  `0x1d8b`) but still not proven Black Garden. The observed runtime-to-readable
  mapping is now checked separately from Black Garden runtime materialization:
  objective strings such as `The Last Array`, `A Lay of the Land`,
  `Front Lines`, `Complete a Bounty`, and `The Dark Beyond` have reproducible
  package rows, and readable Black Garden package rows resolve to title row
  `0x80a616cb` (`The Black Garden`) plus definition rows `0x80a61334`,
  `0x80a61346`, and `0x80a61769`. The Black Garden package raw kinds
  `0x8bf7`, `0x8c09`, `0x9016`, `0x9270..0x9272`, and `0x92c6..0x92c8` still
  have `selected_refs=0` and `runtime_rows=0` across durable captures, so the
  active runtime ID remains unproven. The ignored `.d1/runlogs` corpus likewise
  has no 155-byte runtime rows for those package raw-kind candidates; its
  `0x94b7` and `0x98d4` hits are the named synthetic Black Garden probes or
  broad destination-unlock sweeps, not a captured active Black Garden tuple.
- Added `tools/compare_selected_ref_windows.py` to compare raw selected-load
  reference windows when full snapshots leave `root.0.3.1` in the residual
  body. Comparing initial context `2` to the Moon-unlocked context `2` shows
  the same raw bit band grows from two quest-like hits in a `0x6c`-byte window
  to seven hits in a `0xdd`-byte window (`0x98ba`, `0x9775`, `0x98c1`,
  `0x97c2`, `0x972c`, `0x98f3`, `0x9887`). The full selected bodies have
  thousands of unrelated byte diffs, so this narrows the missing
  selected-history question to that raw ref-table window and the real runtime
  tuple, not a simple top-level `root.0.4/0.5/0.7/0.8` sparse field omission.
- Added `tools/analyze_quest_support_mapping.py`, which joins selected refs,
  runtime tails, package support child rows, and parent-table membership in one
  table. The focused Black Garden run shows the contrast directly: observed
  active `0x98b5/0x98ba/0x98c1/0x98f3` rows have selected refs, runtime rows,
  and flat-parent `0x80aa9895` membership, while candidate `0x94b7` has
  package-family `0x01da` and tail candidate `0x188f` but no observed runtime
  row or selected ref and only the `0x80aa94a3` record-table parent. This
  strengthens the package-side lead while weakening direct `0x94b7` active-row
  pushes as the next useful path.
- Current Black Garden package mapping status remains open. Local package
  string scans resolve readable `The Black Garden` title/description rows, and
  support row `0x80aa94b7` remains the best package-side lead, but scans across
  all 22 durable decrypted PS3 captures still find no active selected ref or
  runtime row for `0x94b7`. No extracted package row currently bridges the
  Black Garden title/activity/support anchors to the observed active
  quest-support parent `0x80aa9895`.
- Re-ran the package-name/support split on the clean research branch.
  `summarize_localized_query_hits.py` over saved QuickTag logs maps observed
  active quest objective strings to package rows and maps `The Black Garden` to
  `0x80a616cb@0x34/0x8639835c` plus
  `0x80a5e1b5@0x6c60/0x55f93db5`; exact lookup for
  `Gloves of the Jade Rabbit` has zero hits in those logs. The package
  definition pass confirms Black Garden `0x01da` rows `0x80a61334`,
  `0x80a61346`, `0x80a61769`, and display row `0x80a616cb`.
  `analyze_quest_support_children.py` finds only `0x01da` family anchors in
  `0x80aa94b7` and its one/two-hop child graph, with no readable
  title/hash/activity anchors. `summarize_runtime_rows.py --traffic-root`
  still finds no `0x94b7` or `0x8e07` runtime rows. This makes the
  package-side readable mapping reproducible but keeps the runtime ID portion
  of the mapping deliverable open.
- Added `tools/analyze_pkg_row_graph.py` and reran it over the current extracted
  package row `.bin` files under `.d1/quest-analysis` and `.d1/runlogs`.
  Readable Black Garden title/display rows such as `0x80a616cb` and
  `0x80a5e1b5` still have zero paths to the observed active support band
  through depth `12`. The package support lead `0x80aa94b7`, however, is not
  isolated: it reaches active parent `0x80aa9895` at graph depth `7` through
  `0x80aa94a3 -> 0x80aa94b8 -> 0x80aac83d ->
  0x80aaa050/0x80aaa06b -> 0x80aad7e5/0x80aad7e6 ->
  0x80aa98b9/0x80aa98d4`, and reaches observed active children such as
  `0x80aa98b9`, `0x80aa98ba`, `0x80aa98c1`, and `0x80aa98f3` at depth `8`.
  This is a support-family/materialization lead, not a solved Black Garden
  runtime identity: `0x94b7` and `0x94b8` still have zero durable selected refs
  or runtime rows; `0x98b9` is an observed transient slot-278 quest-like row;
  `0x98d4` has package support but no durable runtime row.
- A rendered active-quest title control shows this is not unique to Black
  Garden. Exact-reference scans over observed active support tags
  (`0x80aa98ba`, `0x80aa9775`, `0x80aa98c1`, `0x80aa972c`,
  `0x80aa98f3`, `0x80aa9887`) and known rendered package rows for
  `The Last Array`, `A Lay of the Land`, `Complete a Bounty`, and
  `The Dark Beyond` found no row that co-contained an active support anchor
  and the corresponding localized title/objective rows or title hashes. The
  missing mapping is therefore an indirect package-to-runtime materialization
  path, not simply a nearby exact 32-bit title reference.
- Focused immediate-child graph scans keep that split intact. The child tags
  referenced by active support rows (`0x80aad68a`, `0x80aad6af`,
  `0x80aad6b1`, `0x80aad6b7`, `0x80aad714`, `0x80aad731`,
  `0x80aac7ed`) and by the Black Garden support lead (`0x80aa94d1`,
  `0x80aa94d2`, `0x80aa94d3`, `0x80aad57e`) contain no exact known-title
  rows, title hashes, active parent `0x80aa9895`, or observed active support
  tags. The only Black Garden-family hit in that focused support graph remains
  `0x80aa94b7` itself at offsets `0x0c` and `0x70`.
  `tools/analyze_quest_support_children.py` now makes that support-child
  comparison reproducible and also resolves one terminal referenced row for
  each main child slot. The same negative holds through those terminal rows:
  no Black Garden title/global/string rows, title hashes, Mars activity rows,
  active title-control rows, active parent `0x80aa9895`, or `0x80aa94b7`
  anchors appear outside the `0x80aa94b7` support row's family words.
- Parent-record controls now rule out a simple ordinal/sibling substitution
  around the Black Garden support lead, but the schema label changes how the
  result should be read. Local Charm D1 ROI schema identifies
  `0x80801ab5` as `SEntityModel/B51A8080`; therefore
  `0x80aa94a3/ref=0x80801ab5` is best treated as model/asset table evidence
  and a likely false-positive materialization-parent lead, not a quest
  materialization table. Its sibling rows still show useful package context:
  `0x94b6` has support family `0x008e`, `0x94b7` has Black Garden family
  `0x01da` and tail candidate `0x188f`, and `0x94b8` has family `0x027e`;
  all have zero selected refs and zero runtime rows across the tracked
  captures.
- A full `0x80aa94a3` pass makes that negative broader but no longer
  strengthens the runtime-identity claim. All 60 records in the group,
  covering children `0x94b6..0x94c6`, have zero selected-reference hits and
  zero `0x0eb6ac38` runtime rows across the 22 durable decrypted captures.
  Several siblings have diagnostic tail candidates (`0x94b9 -> 0x0e0f`,
  `0x94ba -> 0x100d`, `0x94bb -> 0x110e`, `0x94bc -> 0x1f0e`,
  `0x94c5 -> 0x0a0a`), but each carries a non-Black-Garden support family
  word. The stronger remaining package-side lead is still
  `0x80aa94b7/ref=0x80801b4c`, because it carries Black Garden family words
  at `w0c/w70=0x01da` and the derived tail candidate `0x188f`.
  A reproduced `analyze_pkg_record_runtime_links.py` control finds structured
  parent records only for `0x80aa94b7` among the tested active/Black-Garden
  tags; observed active quest rows calibrate through other parent shapes such
  as flat `0x80aa9895`, not this `0x80801ab5` record table.
- Definition-row and clean-ELF checks narrow the remaining Black Garden path.
  Observed `Nothing Left but the Fall` package definition rows
  (`ref=0x80801806`) are `0x0242` rows that bridge to the readable title
  family `0x01ec` at payload offset `0x28`; the Black Garden
  `0x80801806` rows are smaller `0x01da` rows with zero at `+0x28`, so they
  do not expose a second family word to try as a runtime kind. The clean v1.24
  ELFs contain no exact 32-bit hits or aligned PPC `lis` plus low-immediate
  materializations for `0x80801b4c`, `0x80801ab5`, `0x80801b37`,
  `0x80aa94b7`, `0x80aa98f3`, or `0x80a616cb`. This points back to a
  data-driven package/materialization table rather than a simple client-side
  constant lookup.
- Added `tools/analyze_quest_definition_rows.py` to keep package readable-name
  evidence reproducible and separate from BAP runtime identity. For Black
  Garden, the tool reports `0x80801806` definition rows
  `0x80a61334`, `0x80a61346`, and `0x80a61769` with shape/size word `0x01da`
  and three-entry `0x808018ea` quest-index blocks
  `0x19c3..0x19c5`, `0x19fc..0x19fe`, and `0x1d4a..0x1d4c`. The readable
  display row `0x80a616cb/ref=0x80803484` carries title hash
  `0x8639835c = The Black Garden` and type hash
  `0xbbf83b1e = Quest Step/Quest`. The compact-list row
  `0x81060798/ref=0x80800148` has u16 arrays containing `0x01da` and
  `0x1d4c`; it also contains `0x188f`, but QuickTag resolves
  `0x80a6188f` as `Siphoning Strike`, so that `0x188f` collision should not
  be treated as proof of the BAP tail selector. This strengthens the readable
  package mapping while leaving the selected-character runtime kind/body/tail
  unresolved.
- `tools/analyze_quest_definition_rows.py` now also accepts repeated
  `--tag <full-row-tag>` filters plus optional `--dedupe-tags`, so the exact
  Black Garden definition/display evidence can be reproduced from mixed row
  directories without relying on low-word `--kind` collisions. The canonical
  exact-tag set is `0x80a61334`, `0x80a61346`, `0x80a61769`, and
  `0x80a616cb`, optionally with the active `0x80a5f241` table row for
  package-side raw-kind annotation.
- Re-ran the Black Garden support graph against the current extracted row
  corpus. The support lead `0x80aa94b7` reaches active-family support rows
  `0x80aa98b9` and `0x80aa98d4` at graph depth `6` and reaches the active flat
  parent `0x80aa9895` at depth `7`; readable title rows `0x80a616cb` and
  `0x80a5e1b5` still reach zero active support targets through depth `12`.
  `0x98d4` is therefore a precise next runtime probe candidate, but it has no
  durable selected ref or runtime row, so the Black Garden add-quest
  deliverables remain open.
- Focused support-child and tail-selector rechecks narrow the `0x98d4`
  hypothesis without solving it. `0x80aa98d4` is a normal `0x198`-byte
  `0x80801b4c` active-family support row with no immediate title/hash anchors;
  its `+0x1c` child reaches back to Black Garden package lead `0x80aa94b7`
  through `0x80aa94b8` in the package row graph. If it follows the observed
  `kind - (tail>>3) = 0x954d` band used by `0x98b9/0x98ba/0x98c1`, the
  runtime tail hypothesis is `0x1c3b`. Ignored local runlogs contain only
  synthetic `0x98d4` sweep rows with artificial keys and tail `0x1ba3`, so
  they are negative/diagnostic history, not proof of Black Garden identity.
- Live run `.d1/runlogs/black-garden-98d4-tail1c3b-append-20260619/` tested
  that support-family candidate directly with
  `black-garden-quest-diagnostic?cluster=append&kind=0x98d4&tail=0x1c3b&slot=285&meta=1,100,0`.
  The emitted BAP `0x7b` packet was structurally accepted (`payload_len=1792`,
  sha256 prefix `dd4c0c4c13c94db3`, selected slot `285`, key
  `0x60000019d5b194b7`, runtime tail `0x1c3b`) and expanded the Quest UI to
  `8/32`. It did not render `The Black Garden`; the visible page-1 result is
  consistent with the appended `0x98d4` row materializing as
  `Crucible Forged / Staking a Claim`. Treat `0x98d4/0x1c3b` as another live
  negative for Black Garden runtime identity, not as a freeze/stability issue.
  A follow-up localized-row control resolves `Staking a Claim` uniquely to
  `0x80a605a1@0x34/0x97c7c189` and extracts that row plus representative
  broad `Crucible Forged` rows into
  `.d1/quest-analysis/crucible-98d4-title-extracts-20260619/`. Re-running the
  package graph with those title rows included still finds zero directed or
  undirected paths from `0x80aa98d4` to `0x80a605a1` through depth `10`.
  The refreshed support mapping keeps `0x98d4` as an active-flat-parent
  support row (`0x80aa9895` index `47`, `w0c=w70=0x0118`) with zero durable
  selected refs and zero durable runtime rows. This makes the live `0x98d4`
  render a useful negative control, not a reusable package-title bridge for
  Black Garden.
- Regenerated package/runtime mapping checks on the restored research branch
  leave the Black Garden data gap unchanged. Exact-tag definition analysis maps
  readable `The Black Garden` to definition rows `0x80a61334`,
  `0x80a61346`, `0x80a61769` and display row `0x80a616cb`; their raw active
  kind-table entries `0x8bf7`, `0x8c09`, and `0x9016` still have zero selected
  refs and zero runtime rows across the 22 durable captures. The
  support-mapping table still shows `0x94b7` as package-only
  `0x80aa94b7/ref=0x80801b4c/len=0x25a/w0c=w70=0x01da`, while `0x98d4` has
  active-parent support membership but no durable selected ref/runtime row.
  A package-wide fixed-family scan for `0x01da` at `+0x0c/+0x70` produces
  165 candidates across 29 package IDs with no observed runtime/selected refs,
  so the fixed family word is not a unique runtime selector. Do not repeat
  direct `0x94b7`, `0x98d4`, or broad `0x01da` probes without a new bridge or
  active Black Garden capture.
- A parent-family bridge check further narrows the missing Black Garden
  materialization path. The only package-local `0x01da` support row,
  `0x80aa94b7`, is contained by `0x80aa94a3/ref=0x80801ab5` as three
  structured records and still has zero selected refs/runtime rows. Observed
  active quest rows such as `0x98b5`, `0x98ba`, `0x98c1`, and `0x98f3`
  instead calibrate through flat `0x80801b37` parent bands such as
  `0x80aa9895`. This separates the readable package support lead from the
  active selected-character runtime materialization path; another direct
  `0x94b7` push is not justified without a new bridge.
- `tools/summarize_selected_refs.py` now supports directory/multi-input scans
  plus `--only-hits`, so selected-reference absence is directly reproducible
  against `captures/ps3/traffic`. A concise raw selected-ref rerun prints only
  observed active controls (`0x98b9`, `0x98ba`, `0x98c1`, `0x98f3`) and still
  prints no hits for Black Garden package/support candidates `0x94b7`,
  `0x94b8`, `0x98d4`, or raw definition/kind-table candidates `0x8bf7`,
  `0x8c09`, `0x9016`, `0x9270..0x9272`, and `0x92c6..0x92c8`.
- Direct-tail package-row extraction does not solve the bridge. Observed
  runtime tail selectors do have corresponding `0x80a6....` package rows, but
  those rows are package-side data, not active selected-character runtime
  tuples: observed-tail rows such as `0x80a61b3b`/`0x80a61ba3` still have
  `selected_refs=0` and `runtime_rows=0` in the active kind table, the
  `0x98ba` direct row `0x80a61b6b/ref=0x80801963` is all zeroes, and the
  `0x98f3`/Black-Garden-index rows `0x80a61d8b` and `0x80a61d4c` are large
  `0x808008be` rows with no direct target hits for the tail/family values
  `0x1d8b`, `0x1d4c`, `0x01da`, `0x0242`, or `0x0118`. The direct Black
  Garden support-tail collision `0x188f` remains a readable display row for
  `Siphoning Strike`, not a proven BAP tail selector.
- The package graph bridge from `0x80aa94b7` into the active support band is
  broad rather than a unique Black Garden materializer. Shared row
  `0x80aac83d` appears in 83 scanned hit lines, and shared children
  `0x80aad7e5/0x80aad7e6` appear in 42 each. Bridge siblings
  `0xa050/0xa06b` have no durable selected/runtime rows, while observed
  evidence in the neighborhood remains limited to `0x98b9`, `0x98ba`,
  `0x98c1`, and `0x98f3`; `0x98d4` remains support-only in durable captures.
  Do not repeat direct `0x94b7`, `0x94b8`, `0x98d4`, `0xa050`, or `0xa06b`
  selected/runtime pushes without a new semantic bridge or an active Black
  Garden capture.
- Rechecking graph provenance weakens that bridge as current proof. With only
  the curated `.d1/quest-analysis` row corpus, readable Black Garden
  title/display/definition rows have no path to `0x80aa94b7`,
  `0x80aa9895`, `0x80aa98b9`, or `0x80aa98d4`, and `0x80aa94b7` itself has
  no path to the active support band. The earlier depth-6/7 bridge reappears
  only after adding ignored bridge extracts from `.d1/runlogs`, and it still
  reaches broad `0x0118` active-band rows rather than a readable Black Garden
  materialization. Treat it as non-durable package-neighborhood context, not a
  runtime identity.
- Re-ran inventory seen-state corpus checks. Across 22 durable captures,
  selected item creations have zero suspicious key-bearing later client hits;
  token counts remain `0x0192=3`, `0x0193=17`, `0x0194=0`, `0x0195=7`,
  `0x0196=6`, `0x0389=0`, and `0x0709=0`. In the primary June 16 capture,
  every key-bearing equip/apply hit is still exactly `0x0193 <runtime-key> 00`,
  and targeted created item runtime bodies are unchanged in the later full
  snapshot. This keeps the shimmer/new-state field unidentified.
- Re-ran `tools/analyze_item_action_dispatch.py` against the installed RPCS3
  boot EBOOT (`sha256=81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`).
  The static `0x0194` lead remains a real adjacent item-key action under
  `cui::c_item_progression_reward_item_container`, with the same normalized u64
  runtime-key wrapper shape as observed `0x0193`, but it has no caller outside
  the action table and no durable captured requests. Treat it as an unmapped
  reward-container item action, not a proven ordinary hover/seen clear.
- Identified the Xander selected-account interaction marker row. The unique
  durable `0x15/c802` offer selector is immediately preceded by selected-account
  `0x09` kind `0x05` len `62` frame `79684` at `17:13:04.261`
  (`sha=bedcd8fe`), with `body+0x24 = 0x20000082` decoded as kind-`0x05`
  descriptor index `0x82`, `body+0x28 = 0xc2100000`,
  `body+0x2c = 0x20da0575`, and tail `9418000347e0`. The broader corpus has
  three `0x20000082` rows, all in `20260616-161919`; filtering by either
  `0x20da0575` or tail `9418000347e0` isolates only this final pre-selector
  row. Server-side NPC toggle proof remains open.
- A global kind-`0x05` descriptor rerun over 22 durable decrypted BAP captures
  found 83 `sensor_auth_update` len-62 rows. `body+0x24 = 0x20000082`
  appears only on the three pre-Xander rows in `20260616-161919`, resolving to
  table index `0x82` and the `actions` descriptor pair
  `0x00e3e54c/0x01891798`; the post-accept same-spine control
  `0x2000008a` appears once at frame `84406` and resolves to the byte
  comparator pair `0x00e3ce00/0x01891798`. This strengthens the Xander
  offer-state classifier but still leaves the visible toggle proof open.
- `tools/analyze_selected_account_state_rows.py` now classifies the first
  descriptor routine in `--decode-kind05-lookup` and
  `--dump-kind05-static-range`. The Xander pre-offer `index=0x82/actions`
  rows print
  `schema_hint=actions@0x3c,targetPlatform@0x48,vectorConversion@0x54` and
  `descriptor_fn=build_compare_action_vectorConversion_span_0x1f4:generated_tuple=byte,u16,u16:compare_helper=0x00e3e318`;
  post-accept `index=0x8a/actions` has the same schema hint but prints
  `descriptor_fn=u8_nonzero_diff`. This makes the action-vector/comparator
  split reproducible from the tool and reinforces that the missing NPC proof is
  backing selected-account `actions.vectorConversion`/vector state, not an
  isolated `body+0x24` bit flip.
- The same static decoder now labels companion `actions.vectorConversion`
  descriptor-table entries: `index=0x1a8` builds from input with flag `0`,
  `index=0x1d2` builds from input with flag `1`, `index=0x2a4` copies then
  dispatches the vectorConversion span, and `index=0x2f8` resolves then
  compares the span. These routines have descriptor-table pointer hits but no
  direct branch callers, so the next NPC proof path is materializing or
  replaying a compatible action descriptor entry/span rather than another
  scalar mutation of the `0x82` comparator selector.
- A durable selected-account corpus scan for those descriptor low indices at
  `body+0x24` finds only six rows across 22 captures, all kind `0x05`.
  `raw=0x20000082` appears only on the three pre-Xander rows in
  `20260616-161919`; `raw=0x2000008a` appears once as the post-accept control;
  `raw=0x00000082` appears once as an ordinary 40-byte row; and the only
  companion selector observed on the wire is `raw=0x000022a4` in
  `20260604-192525`, followed by an ordinary `0x0f` poll. No
  `body+0x24` rows use companion indices `0x1a8`, `0x1d2`, or `0x2f8`. This
  gives one wire-encoding control for `copy_action_vectorConversion_then_dispatch`
  but still does not prove a visible NPC affordance toggle.
- Expanding the same corpus scan to include companion compare descriptor
  `0x83` finds 18 rows, still all kind `0x05`. The extra rows are
  `build_compare_action_vectorConversion_span_0x800` cases and branch to
  ordinary polls/reports or unrelated requests, not the Xander `0x15/c802`
  selector. This keeps the proof boundary on the decoded backing
  `actions.vectorConversion` state for the final `0x82` row, not on merely
  finding any vectorConversion descriptor-family row.
- The lone `0x2a4` wire hit is ordinary in its original capture context. In
  `20260604-192525` it sits between same-shape kind-`0x05` len-40 rows with
  `body+0x24 = 0x0000228c` and `0x000022b4`, all under the same `actions`
  descriptor metadata family. The analyzer now resolves those adjacent table
  entries as `0x28c=copy_f64` and `0x2b4=copy_u64`, while `0x2a4` remains
  `copy_action_vectorConversion_then_dispatch`. The next client request is a
  normal `0x0f` poll, and the nearby `0x15` branch requests occur before this
  trio. Treat `0x2a4` as a descriptor-encoding control, not a direct NPC branch
  trigger.
- A full package-local support-family scan strengthens the exclusivity of the
  package-side Black Garden lead without solving runtime identity. Extracting
  all 1,593 `ref=0x80801b4c` rows from `ps3_globals_0154_5.pkg` and scanning
  fixed support-family offsets `+0x0c/+0x70` for `0x000001da` finds only
  `0x80aa94b7/ref=0x80801b4c`. A broad raw-word scan also finds
  `0x80aa8e07`, but that is a false positive: its first word is the row length
  `0x1da`, while its fixed family slots are `w0c=0x0000014a` and `w70=0`.
  Following `0x8e07` children finds no Black Garden title/global/hash anchors.
  `tools/analyze_pkg_support_child_rows.py` now has
  `--family ... --only-family-hits` for this fixed-offset check.
- The Black Garden `0x808018ea` quest-index blocks now have package-side
  active kind-table resolution, but this still does not solve the active
  selected-character quest ID. Extracting rows
  `0x80a619c3..0x80a619c5`, `0x80a619fc..0x80a619fe`, and
  `0x80a61d4a..0x80a61d4c` from the merged package view shows the first six
  are `ref=0x80801806` rows and the last three are `ref=0x808008be` rows.
  `tools/analyze_quest_definition_rows.py --kind-table-row` maps the parent
  Black Garden definition rows to raw active-table kinds `0x8bf7`,
  `0x8c09`, and `0x9016`; the first two quest-index triples map to raw kinds
  `0x9270..0x9272` and `0x92c6..0x92c8`; `0x1d4a..0x1d4c` do not appear in
  the active `0x80a5f241` table. Across the durable decrypted PS3 capture
  corpus, `summarize_runtime_rows.py` finds no `0x0eb6ac38` runtime rows for
  those nine package-side raw kinds, and selected-reference range scans of the
  June 16 quest captures show nearby inventory kinds but none of those exact
  Black Garden package-side kinds. Observed active quest runtime kinds
  `0x98b5`, `0x98ba`, `0x98c1`, and `0x98f3` remain absent from
  `0x80a5f241` and still calibrate through selected refs, runtime rows, and
  the flat `0x80aa9895` support-parent band instead. Treat the new
  `0x8bf7/0x8c09/0x9016/0x9270..0x9272/0x92c6..0x92c8` set as readable
  package/investment evidence for Black Garden, not as working active quest
  runtime IDs.
- `tools/analyze_quest_definition_rows.py` can now join those package-side raw
  kind-table hits to selected-reference and runtime-row counts from tracked
  captures with `--traffic-root`. Re-running it over the exact Black Garden
  definition/display/index tags reports zero selected refs and zero
  `0x0eb6ac38` runtime rows for every package-side raw kind
  (`0x8bf7`, `0x8c09`, `0x9016`, `0x9270..0x9272`, and
  `0x92c6..0x92c8`). A known rendered control is the same shape:
  `Nothing Left but the Fall` package rows resolve to raw kinds
  `0x881e`, `0x8d26`, `0x8d56`, `0x8d63`, and `0x93dd`, also with zero
  selected/runtime observations, while the observed active runtime kinds
  `0x98b5`, `0x98ba`, `0x98c1`, and `0x98f3` still have selected refs,
  runtime rows, and active support-parent membership. This closes the current
  "try the active kind-table raw package IDs as active quest IDs" route.
- A known rendered quest control now shows the same split is not Black
  Garden-specific. `Nothing Left but the Fall` package definition rows
  `0x80a60f5b`, `0x80a61463`, `0x80a61493`, `0x80a614a0`, and
  `0x80a61ba6` are active `0x80a5f241` entries with package-side raw kinds
  `0x881e`, `0x8d26`, `0x8d56`, `0x8d63`, and `0x93dd`; the title/display
  row `0x80a615e4` is not in that table. A widened
  `analyze_quest_support_mapping.py --kind-min 0x8000` join across all
  durable decrypted captures shows those package-side raw kinds have no
  selected refs or `0x0eb6ac38` runtime rows, while rendered active runtime
  kinds `0x98b5`, `0x98ba`, `0x98c1`, and `0x98f3` still have selected refs,
  runtime rows, and flat `0x80aa9895` parent membership. Therefore
  `0x80a5f241` currently identifies package investment/definition rows for
  quests, not the selected-character active quest runtime IDs the server must
  emit.
- The direct low-word `0x94b7` candidate is now known to collide with active
  item-kind resolution. `tools/item_kind_catalog.py --lookup-compact-kind
  0x94b7` resolves it through the active `0x80a5f241` kind table to
  `0x80a625ef/ref=0x80801806` with public hash `0x4b7a2b71`. Extracting and
  decoding that row identifies it as a `D1 InventoryItemDefinition`-shaped
  row, not a selected-character quest runtime row. This explains why live
  `0x94b7` Quest UI probes can render item-like/Jade Rabbit content and
  further rules out repeating direct `0x94b7/0x188f` pushes as Black Garden
  proof; keep `0x80aa94b7` only as package-side support evidence until a
  materialization bridge or active Black Garden capture is found.
- The newer support-graph bridge from `0x80aa94b7` into active-band rows is
  now bounded. `0x80aad7e5` and `0x80aad7e6` directly connect to
  `0x80aa98b9` and `0x80aa98d4`, and the graph reaches active parent
  `0x80aa9895`, but `scan_pkg_row_refs.py --summary-only` shows the bridge
  connectors are generic: `0x80aac83d` hits 83 local row files and
  `0x80aad7e5/e6` hit 42 each. The tiny `0x80aad7e5/e6` rows are identical
  12-byte payloads, so this is broad support-neighborhood context, not a
  specific Black Garden materialization bridge.
- The current observed active-quest runtime table is now reproducible with
  `tools/analyze_quest_support_mapping.py` over the 22 durable captures plus
  extracted support/parent rows. It maps the known selected/runtime kinds to
  readable labels and packet evidence as follows: `0x972c = Bounty Hunter /
  Complete a Bounty`, `0x9775 = Patrols 101 / A Lay of the Land`,
  `0x97c2 = Path of the Striker / Slay Enemies`, `0x9887 = Against the Hive /
  The Dark Beyond`, `0x98b5/0x98ba = Nothing Left but the Fall / The Last
  Array`, and `0x98c1 = Legend of the Titan / Front Lines`. The table also
  keeps `0x975b`, `0x9773`, `0x98b9`, and `0x98f3` as observed but not fully
  readable-name-proven active rows. This improves the observed-ID mapping, but
  the deliverable remains open because no selected/runtime row is proven for
  `The Black Garden`.
- A package-wide Docker/Oodle scan corrects the scope of that exclusivity:
  fixed-slot `0x01da` support rows are not globally unique. Across the merged
  package view, `ref=0x80801b4c`, size-`0x25a` rows with paired `+0x0c/+0x70`
  family hits produce 165 low-word selector candidates, including `0x94b7`.
  None of those 165 selector lows appears as selected-character refs or
  `0x0eb6ac38` runtime rows across the 22 durable decrypted PS3 captures.
  The same support-row size window has no Black Garden title hash
  `0x8639835c`, and only the older `0x80a58447/ref=0x8080035a` presentation
  row carries title/description hashes `0x55f93db5`/`0x679f807e`. Treat
  `0x80aa94b7` as a package-local Black Garden support clue, not a proven
  runtime identity.
- Added `tools/analyze_pkg_family_scan_csv.py` so the package-wide support
  family result is reproducible from saved CSV artifacts. Running it over
  `type10-size400-800-word1da.csv` with `--traffic-root captures/ps3/traffic`
  reports the same 165 fixed-slot candidates across 29 packages, with
  `runtime_kinds=0` and `selected_kinds=0`. This makes the global negative
  explicit and keeps `0x94b7` classified as one member of a broad package-side
  family set, not a unique Black Garden runtime selector.
- The same helper can now disable the default ref/size/offset/endian filters
  for a broad raw-scan join. With `--any-ref --any-size
  --no-required-offsets --endian any`, the saved Black Garden `0x01da` scan
  produces 456 raw candidates across 108 packages and still has
  `runtime_kinds=0` and `selected_kinds=0` across `captures/ps3/traffic`. The
  nearby saved `0x0474` scan has 13 broad candidates, zero selected/runtime
  observations, and no `0x80801b4c` support-row candidates. This removes
  another obvious low-word candidate route; the remaining Black Garden path is
  still an uncaptured materialization bridge or a true active-Black-Garden
  capture.
- Extending the fixed Black Garden `0x01da` support-family join from durable
  captures to 506 ignored local runlog traces adds no new retail-like active
  evidence. The only local selected/runtime hits among the 165 fixed
  `ref=0x80801b4c`, size-`0x25a` candidates are `0x80aa94b7/kind=0x94b7`,
  and every matching `0x0eb6ac38` row comes from the known synthetic
  Black-Garden diagnostic runlogs (`tail=0x188f`, `0x188b`, or `0x1d4c`, key
  `0x60000019d5b194b7`). Treat local `0x94b7` hits as probe provenance only,
  not as an observed active Black Garden runtime identity.
- `tools/analyze_pkg_family_scan_csv.py` now also joins saved package-wide
  CSV candidates to extracted support parent rows. Rechecking the broad
  Black Garden `0x01da` scan against
  `.d1/quest-analysis/support-parent-tables-20260618*` and the active
  `0x80801b37` parent extracts finds `parent_kinds=23` but
  `marked_parent_kinds=0` when marking observed active quest kinds
  `0x98b5`, `0x98ba`, `0x9775`, `0x98c1`, `0x98f3`, `0x972c`, and
  `0x9887`. The fixed `ref=0x80801b4c`, size-`0x25a`, `+0x0c/+0x70`
  support-row filter has only two parented candidate kinds and still
  `marked_parent_kinds=0`; `0x80aa94b7` remains only under the
  `0x80801ab5` SEntityModel parent, not in an active quest-control parent
  group.
- Added `tools/analyze_pkg_scan_cooccurrence.py` to join saved package-wide
  scan CSVs by full row tag and package. Rechecking the fixed `0x01da`
  support candidates against the Black Garden title/description hash scans
  finds no same-tag and no same-package co-occurrence for `0x55f93db5`,
  `0x679f807e`, or `0x8639835c`. The nearby `0x26a` paired-offset variant is
  also negative. This further weakens a direct support-row-to-title bridge in
  the currently saved scan window.
- `tools/analyze_pkg_scan_cooccurrence.py --nearest` now makes that negative
  more explicit. The nearest fixed-slot `0x01da` support-family row to the
  saved Black Garden title/description hash row `0x80a58447/pkg=0x012c` is
  still `0x80aa94b7/pkg=0x0154`, with package distance `0x28` and index
  distance `0x1070`. It is the nearest saved support clue, but it is not in
  the same package/row as the readable title/description hashes and still has
  zero selected/runtime observations.
- The same CSV helper checked the nearby `ref=0x80801b4c`, size-`0x26a`,
  paired `+0x0c/+0x80` variant. It produces only three package-side
  candidates, including `0x80a6a557` near the Black Garden definition package
  band, but again `runtime_kinds=0` and `selected_kinds=0` across the durable
  BAP corpus. Treat this as another package-family clue, not a runtime bridge.
- Live probe `.d1/runlogs/black-garden-tail1d4c-meta0-20260619/` rules out
  the simplest use of readable definition/index value `0x1d4c` as the BAP tail
  selector. The push
  `black-garden-quest-diagnostic?tail=0x1d4c&meta=1,93,0` fired at keepalive
  45 and decoded as context `63`, sequence `0x107`, selected/runtime key
  `0x60000019d5b194b7`, kind `0x94b7`, tail `0x1d4c`, selected metadata
  `1,93,0`, and payload SHA prefix `0167998de49297e8`. The Quest page
  accepted it structurally (`2/32` to `3/32`) but rendered the same
  blank-title/`Gloves of the Jade Rabbit` card, not `The Black Garden`.
  Treat `0x1d4c` as a negative tail variant for kind `0x94b7`, not as a
  working Black Garden identity.
- Added a second narrow diagnostic shape for the surrounding-state hypothesis:
  `black-garden-quest-diagnostic?cluster=replace-98f3&meta=1,93,0` emits the
  later Moon-unlocked high-slot quest cluster (`278..284`) with runtime
  children, but replaces captured slot `283`/`0x98f3` with the candidate
  Black Garden `0x94b7` row. Live run
  `.d1/runlogs/black-garden-cluster-replace98f3-20260618/` proves the cluster
  packet is accepted and changes the Quest page from `2/32` to `7/32`, but it
  still does not render `The Black Garden`: the replaced row appears as
  `Gloves of the Jade Rabbit`, and page 2 contains only
  `Against the Hive / The Dark Beyond`.
- Added `cluster=append` for the same diagnostic mode to preserve the observed
  high-slot cluster and append the candidate row as slot `285`. Live run
  `.d1/runlogs/black-garden-cluster-append-slot285-direct-20260619/` emitted
  context `61`, sequence `0x107`, count `101`, slots `278..285`, including
  retained slot `283` kind `0x98f3` and appended slot `285` kind `0x94b7`,
  key `0x60000019d5b194b7`, metadata `1,100,0`. The Quest page changed from
  `2/32` to `8/32`, so the packet was accepted structurally, but the appended
  row still rendered as the blank/Jade Rabbit card instead of
  `The Black Garden`. This rules out simple post-`Against the Hive` slot
  append with the current `0x94b7/0x188f` runtime tuple.
- Added a deterministic no-cursor orbit-to-Tower launch flow:
  `tools/input_examples/orbit_launch_tower.yml`. It starts from orbit,
  presses `SET DESTINATION`, selects Tower, launches, and captures staged
  screenshots under `.d1/runlogs`; `rpcs3ctl.py flow --output-dir` still adds
  the helper's numbered per-step screenshots under the supplied run directory.
- Live run `.d1/runlogs/black-garden-diagnostic-20260618-014904/` proves that
  the diagnostic packet can be pushed on the cleaned branch without freezing,
  porpoise, or disconnecting the client. The packet decoded exactly as
  intended, but the Quest UI stayed at `2/32` and did not render
  `The Black Garden`; the page spinner remained visible. Treat this as a
  negative UI-admission result for the old slot-`279` `0x94b7/0x188f`
  candidate tuple, not as a successful add-quest proof. The current diagnostic
  constants now use the observed `0x98f3` sparse selected-reference slot
  `283`.
- Added raw full-snapshot scanning to `tools/summarize_selected_refs.py` for
  selected-character load blobs where the schema walk leaves the compact
  reference area in residual body data. Raw hits now include the three optional
  selected-reference metadata fields after the runtime key, which allows later
  full snapshots to be compared against sparse creation/equip deltas.
- Added `tools/summarize_runtime_rows.py` to report `0x0eb6ac38` child keys,
  `root.3` compact kinds, embedded-key matches, and the empirical
  `0x6b..0x6c` tail selector without dumping the full schema tree.
- Added `tools/analyze_quest_state_refs.py` to combine full selected-load
  quest-like refs, generated `0x0388` vendor and `0x0321` talent exchanges, runtime
  kind/tail summaries, and the current short objective-counter tuple decode in
  one reproducible command.
- Added `tools/analyze_selected_account_offers.py` to group selected-account
  `0x15` query/offer selectors with nearby server state rows and following
  `0x0b` materializer responses.
- Added `tools/analyze_selected_account_materializers.py` to compare
  selected-account `0x0b` materializer rows; it shows the Xander offer row is
  a full header/body-layout/tail branch variant, not an ordinary same-target
  materializer with only a swapped offer tail.
- Added `tools/analyze_inventory_lifecycle.py` to correlate runtime item rows,
  selected-reference creation metadata, generated `0x0193` item-key actions,
  and later full-snapshot selected-reference metadata.
- Added `tools/build_selected_ref_push.py`, a narrow offline builder for
  selected-character `0xeb4b8439.root.0.3.1` sparse deltas in the
  `d1-server -bap-push-hex` format. Use it for controlled row-admission
  probes without adding another live mutation hook.
- Live orbit push verification on the cleaned branch proved the generic
  encrypted BAP push path works. Replaying the later captured
  `Nothing Left...` frame-`1614` progression bundle verbatim is rejected by the
  current Titan state and disconnects with `porpoise`, but the state-coherent
  frame-`1280` active-quest bundle succeeds when its p4 resource sequence is
  rewritten from captured `0x0f` to live `0x107`. Run
  `.d1/runlogs/quest-push-initial-975b-seq107-20260618/` changed the Quest UI
  in orbit from `A Titan Rises / Retrieve Your Ship` to
  `Nothing Left but the Fall / Talk to Zavala` without an immediate disconnect;
  the emitted BAP `0x7b` was local context `60`, frame order `144`, payload len
  `5630`, sha256 prefix `5d336b12d019b904`.
- Live inventory probing with a generated sparse selected-reference delta
  cleared `entry.2` for the known equipped control item
  `0x60000019d5aac2d8` at slot `44`. The push fired once on the encrypted
  path, then the client sent BAP `0xab` and disconnected to `porpoise`.
  Treat this as a negative for a blind static `entry.2` clear as a safe
  shimmer toggle; it does not provide UI proof of the actual seen bit.
- Live no-RSP inventory hover/open control
  `.d1/runlogs/inventory-no-rsp-hover-open-20260618/` drove
  `tools/input_examples/select_titan_inventory_primary.yml` to the primary
  slot hover/open screenshots on the marker-free main-built server. The BAP
  trace produced only normal select/refresh generated tokens (`0x01f7`,
  `0x00ce`, `0x01f8`, `0x02be`, `0x00cd`, `0x0068`) and zero `0x0193` or
  `0x0194` requests. This is a clean negative for already-visible primary-slot
  hover/open as a key-bearing item action, but not a shimmer-clear proof
  because the target item was not newly acquired/unseen.
- Added a narrow, disabled-by-default server push mode
  `-bap-push-mode inventory-acquisition-diagnostic`. It replays the captured
  Sterling Treasure acquisition bundle from `20260616-161919` context `755`
  (`0xeb4b8439` selected child plus `0x0eb6ac38` runtime item
  `0x60000019d5b18807`) while rewriting the p4 parent sequence from the live
  session. This gives the next UI run a state-coherent "new item received"
  packet without claiming the persistent shimmer/seen bit is known.
- Added deterministic inventory-tab verification flow:
  `tools/input_examples/select_titan_inventory_tab.yml`. It starts at title,
  selects the Titan, opens the Start menu, pages to the `inventory` tab with
  `R1`, and captures the open inventory-tab screenshot.
- Live run `.d1/runlogs/inventory-acquisition-diagnostic-20260618/` sent that
  acquisition packet at keepalive `75` on the encrypted path. The server
  logged one BAP `0x7b` push, local context `101`, payload len `518`,
  sha256 prefix `535f8881af86025d`, rewritten p4 sequence `97`, and the client
  continued sending keepalives/generated refreshes until manual shutdown. This
  proves the state-coherent acquisition bundle is accepted, but still does not
  identify or toggle the persistent shimmer/seen bit.
- Live run
  `.d1/runlogs/inventory-acquisition-inventory-tab-trigger20-20260619/` drove
  the deterministic inventory-tab flow, then sent the same state-coherent
  acquisition bundle at keepalive `20`. The visible inventory page changed
  from Materials `4/20` to `5/20` and inserted the new material stack. Server
  log lines `183..184` record the exact emitted BAP `0x7b`: payload len `518`,
  sha256 prefix `535f8881af86025d`, item key `0x60000019d5b18807`, local seq
  `41`. This is a live UI proof for server-driven item acquisition/new-item
  admission, not yet proof of the persistent shimmer/seen bit.
- Live run `.d1/runlogs/inventory-acquisition-hover-new-material-20260619/`
  repeated the accepted acquisition while already on the inventory tab, then
  hovered the newly inserted fifth Materials stack. Clean screenshot
  `inventory-hover-new-material.png` shows the `YELLOW CHROMA` tooltip for
  item key `0x60000019d5b18807`. Server log lines `182..183` record the exact
  emitted BAP `0x7b`: payload len `518`, sha256 prefix
  `535f8881af86025d`, captured context `755`, captured sequence `395`, local
  seq `41`. After the hover, the client sent only keepalives and periodic
  generated-completion refreshes; no request contained the new item key, no
  `0x0193`/`0x0194`/similar item action appeared, and the `0x02be` body diff
  was generic rather than item-keyed. The acquisition refresh changed only
  `+0x0429/+0x042a`, pre-hover refreshes were byte-identical, the post-hover
  refresh changed only `+0x0429`, and searches for key `0x60000019d5b18807`,
  kind `0x954b`, and `YELLOW CHROMA` had zero hits. This rules out hover over
  this newly acquired material as a packet-emitted seen clear, but still does
  not identify the persistent shimmer/seen bit.
- `tools/summarize_server_bap.py` now makes that live-run negative
  reproducible from `d1-server.log` alone. Running it with
  `--key 0x60000019d5b18807 --generated-summary --summary-only` reports
  `key_hits=0` for every generated-token group, including eight `0x02be`
  refreshes after acquisition/hover. Running
  `--generated-body-summary 0x02be` prints the same one/two-byte generic
  refresh diffs and zero key/kind/name needle hits. This keeps the hover result
  grounded even though that run has no `decrypted_bap.jsonl` sidecar.
- Added `-bap-push-mode inventory-acquisition-meta3-diagnostic` as the next
  field-level live probe for the optional third selected-reference metadata
  hypothesis. It emits the accepted Sterling acquisition bundle, then emits a
  selected-only follow-up at the next live p4 sequence preserving the four
  sparse entries from captured context `755` while changing slot `59`
  (`0x60000019d5b18807`) from `meta=1,109,-` to `meta=1,109,0`. This is not a
  checked shimmer proof until a live UI run shows a visible new/shimmer
  difference.
- Live run `.d1/runlogs/inventory-meta3-diagnostic-20260619/` sent that
  two-packet probe at keepalive `75`. The server logged the accepted
  acquisition push (`0x7b`, payload len `518`, sha256 prefix
  `535f8881af86025d`, live p4 sequence `101`) and the selected-only follow-up
  (`0x7b`, payload len `298`, sha256 prefix `4d0121b2282524c2`, live p4
  sequence `102`). The client stayed connected through later keepalives and
  generated refreshes, but the pre/post screenshots showed no visible change
  on the character/loadout screen. Treat this as a negative for the isolated
  `meta=1,109,- -> 1,109,0` follow-up as a visible loadout shimmer toggle; the
  persistent inventory new/shimmer bit remains unidentified.
- Live inventory-tab follow-up
  `.d1/runlogs/inventory-meta3-inventory-tab-delay-20260619/` repeated the
  same two-packet probe while the Materials page was visible, with a 20 second
  delay between acquisition and the selected-only `meta=1,109,- -> 1,109,0`
  packet. The first push fired at keepalive `20` (`0x7b`, payload len `518`,
  sha256 prefix `535f8881af86025d`, local seq `41`) and changed Materials
  `4/20 -> 5/20`; the second push fired at `20:02:13.602` (`0x7b`, payload
  len `298`, sha256 prefix `4d0121b2282524c2`, local seq `42`). The client
  stayed connected through later `0x02be` refreshes. Screenshots before,
  between, and after the pushes prove packet-safe state admission on the
  inventory tab, but the acquisition-only control already shows the same stable
  fifth-stack presentation. Treat this as another negative for a proven visible
  shimmer/seen toggle; keep the field unidentified.
- Visual crop checks over the same meta3 inventory-tab run keep that negative
  bounded. Comparing the Materials tile regions before and after the
  selected-only `meta=1,109,- -> 1,109,0` follow-up shows the inserted fifth
  tile changes no more than the existing first four tiles; the visible
  difference is a row-wide animation/cursor-light phase, not a fifth-tile-only
  server-toggle effect.
- `tools/analyze_item_action_dispatch.py` now decodes the nearby
  `cui::c_investment_item_widget` and
  `c_cui_loot_pickup_item_server_message_component` UI tables into local byte
  stores. The investment table writes `state_byte` values `2,0,2,1,0,3`; loot
  pickup writes state bytes `0..4` and display bytes `0,1,1,2,2`. These are
  local enum/display state updates, not generated request builders or a
  persistent selected/runtime item-row shimmer field.
- The same analyzer now preserves the deeper investment-widget static path:
  render/update entry `0x007d70a8`, state mapper `0x007d6fa0`, flag helper
  `0x00470554`, status helper `0x004704e0`, fallback item lookup
  `0x004703c4`, and deferred item-id status/cache update
  `0x007d7358 -> 0x0046ff4c`.
  Instruction checks confirm the widget sets a deferred flag at byte `+0x72`
  and item id at halfword `+0x70`, reloads that item id, calls the local
  status/cache update helper, and then clears `+0x72`. The status helper reads
  byte `+0x50d0` from the item/status object and maps it through a local
  classifier; the flag helper only ORs bits into a local stack byte from
  client-global/UI predicates. The only direct byte store to `+0x50d0` found
  in the checked static slice writes constant enum `5` from a status
  aggregation routine, not a decoded item-row value. The `0x0046ff4c` target is
  a status/cache update helper, not a proven seen-clear mutator. This is a
  narrowed static presentation path, not a solved server-side shimmer field.
- Added `-bap-push-mode inventory-gear-acquisition-diagnostic` for the
  captured gear grant from `20260616-161919` context `733`: selected slot
  `44`, compact kind `0x8145`, runtime key `0x60000019d5aac2d8`, metadata
  `1,98,-`, plus its `0x0eb6ac38` runtime item child. Live run
  `.d1/runlogs/inventory-gear-acquisition-trigger10-20260619/` proves the
  packet is accepted when fired at `post-keepalive-10`: the server emitted one
  BAP `0x7b`, payload len `437`, sha256 prefix `0050e05fdc396caf`, and the
  client continued through keepalives `11..19` plus a later `0x02be` refresh.
  The saved screenshots show only the character/loadout screen, not the
  carried-item list, so this is packet-admission/stability evidence rather
  than a visible new/shimmer proof.
- Inventory selected-summary scanning now shows where `0x0193` equip/apply
  responses put targeted item keys in the 388-byte `eb4b8439` summary rows.
  `tools/analyze_inventory_lifecycle.py --scan-selected-key-payloads` finds
  byte-aligned big-endian key-table hits at stable offsets such as `0xd9`,
  `0xf9`, and `0x101`. The two focused created-then-equipped controls enter
  that table in their `0x0193` responses, while the three Sterling-created
  rows have no selected-summary key-table hits in the primary capture. This
  supports the model that `0x0193` is equipment/container summary movement,
  not a standalone hover/seen clear.
- Added `tools/find_inventory_seen_candidates.py` to scan the durable decrypted
  BAP corpus for created selected-character item rows whose runtime keys appear
  in later client packets. Across all tracked captures, it finds 24 created
  selected item rows and 10 later key-bearing client hits; every hit is the
  known big-endian `0x0193 <runtime-key> 00` equip/apply shape, with no
  repeated or non-`0x0193` key-bearing seen-clear candidate. In the primary
  capture specifically, the three Sterling acquisition rows still have zero
  later client key hits.
- Optional compact-kind scanning in `tools/find_inventory_seen_candidates.py`
  now confirms the Sterling rows do have later client-side kind-only hits, but
  only in selected-account incident reports immediately after acquisition:
  `0x954f` at `17:17:50.459` and `0x954b` at `17:18:07.910`/`17:18:15.387`.
  These packets do not carry the Sterling runtime keys, and duplicate same-kind
  rows share the `0x954b` hit, so they are acquisition/report evidence rather
  than per-item hover/equip/seen-clear proof.
- The broad compact-kind scan over primary capture item kinds reinforces that
  negative. Created-then-equipped controls also emit acquisition-adjacent
  kind-only selected-account incidents before their later `0x0193` requests
  (`0x8164` at `17:15:53.975`, `0x8145` at `17:15:58.179`), and common item
  kinds appear repeatedly in unrelated world/vendor traffic. Compact-kind
  payload hits are therefore report correlation, not per-instance
  shimmer/seen-clear state.
- Non-BAP surfaces in the primary Sterling capture do not add an item-seen
  path: `decrypted_demonware210.jsonl` is empty, HTTPS contains only the
  SignOn/content bootstrap, and targeted searches for the Sterling runtime keys
  and compact kinds outside BAP find no payload hits. The remaining observable
  protocol evidence for that run is the BAP lifecycle above.
- The post-Sterling window in `20260616-161919` has now been rechecked without
  assuming the three new runtime keys are enough to prove seen-clear behavior.
  The run log records the Sterling use at `17:17:50` and Moon launch at
  `17:18:54`, but no hover/inspect/equip note between them. The BAP stream
  creates three selected-character item refs at contexts `753..755`
  (`0x60000019d5b180f4`, `0x60000019d5a3ede0`,
  `0x60000019d5b18807`), then later selected-character p4 contexts
  `756/759/761/763` have `root.0.3.1` entries `0` and no later key-bearing
  `0x0193`. Treat the Sterling rows as acquisition-only evidence in this
  capture; they do not currently prove a hover/inspect/equip seen-clear path.
- Full selected-child schema decode with key `0x200000000ef35ec8` and handle
  `0x80801743` makes the acquisition/history-looking groups less promising as
  shimmer candidates. `0x0195` claim contexts `750/751` carry the same
  `root.0.4/root.0.9/root.0.10` group family without creating item rows
  (`root.0.4.0 = 15 -> 0`, `root.0.4.1 = 63 -> 64`,
  `root.0.10.0 = 41 -> 42`), while Sterling acquisition contexts
  `753..755` continue that stream (`root.0.4.0 = 3/6/9`,
  `root.0.4.1 = 67/70/73`, `root.0.10.0 = 45/48/51`) and touch a
  16-entry `root.0.4.2` ring. Treat these fields as claim/acquisition history
  counters, not per-item persistent new/shimmer bits.
- `tools/analyze_inventory_lifecycle.py --timeline` now checks chronological
  selected-reference appearances, including metadata-only slot updates near
  the created slot. The two equipped controls get `0x0193` response entries
  such as `slot44:-,1,-` and `slot85:-,5,-` without repeating the runtime key;
  the three Sterling rows have no post-create selected-reference timeline
  update in the primary capture. Their later `meta2=0` values appear only in
  the later full snapshot, so that pattern is weaker as a seen/shimmer clear
  candidate and remains unproven.
- Xander probing now has a live admission proof for the three-row pre-selector
  state burst (`79358`, `79542`, `79684`). With wrapper-managed RPCS3,
  `--stun-listen-ip 127.0.0.2`, selected-account continuation flags, and
  `post-id-0x08-40`, the server sent all three token-rewritten `0x09` rows
  before teardown. The client stayed in ship/loading and did not prove a
  visible Xander affordance.
- Xander follow-up has now tested both frame-`79696` materializer pairing and
  a focused 16-row pre-selector selected-account world-state window extracted
  from `17:12:58.6..17:13:04.3`. Both paths were packet-admitted with live
  selected-account token rewrite. The 16-row run
  `.d1/runlogs/xander-state-window16-pertrigger-20260618/` sent all rows
  (`push_index=16`, `push_count=16`), but the client did not emit the unique
  `0000c802000000000000` Xander offer selector and screenshots remained in
  orbit/ship/loading. Treat this as a negative for that early-timed focused
  window, not for earlier/larger Tower selected-account state generally.
- Offline Xander follow-up now makes the next larger probes concrete. The
  strict captured lookback before the Xander selector is 17 kind-`0x05` rows
  from `17:12:56.9..17:13:04.3`, not the 16 rows already tested; the omitted
  row is frame `79226`/ctx `206`, body len `80`. The broader connection-20
  pre-Xander selected-account response slice from `17:12:23.6..17:13:04.3`
  contains 84 `0x09` rows (`18813` payload bytes), including a kind-`0x05`
  len-`1597` row, large `0x0b` materializers, and 61 total kind-`0x05` state
  rows.
- Live Xander follow-up
  `.d1/runlogs/xander-state-window17-pertrigger-20260618/` has now tested the
  strict 17-row kind-`0x05` lookback. The server sent all 17 token-rewritten
  selected-account `0x09` rows (`push_index=17`, `push_count=17`), including
  the omitted frame `79226` row, but the client did not emit the unique
  `0000c802000000000000` Xander offer selector. Screenshots remained in
  ship/loading and then `porpoise`, so this is a packet-admission negative for
  visible Xander affordance proof at early replay timing.
- Live Xander follow-up
  `.d1/runlogs/xander-state-window61-burst-20260618/` tested the broader
  connection-20 `17:12:23.6..17:13:04.3` kind-`0x05` slice. The server sent
  all 61 token-rewritten selected-account `0x09` rows
  (`push_index=61`, `push_count=61`), including the large body-len-`1597`
  row and the full strict 17-row lookback. The client still did not emit the
  unique `0000c802000000000000` Xander selector; it continued through
  `0x2f`/large `0x25`/`0x0f` polling and then the terminal short kind `0x15`
  path, with the flow checkpoint still in ship/loading. This is another
  early-timing packet-admission negative.
- Live Xander follow-up
  `.d1/runlogs/xander-state-window84-burst-20260618/` attempted the full
  84-row conn-20 selected-account `0x09` slice, including non-`0x05`
  setup/materializer rows. The server built the 84-packet plan and sent the
  first 30 token-rewritten rows, through the first two large kind-`0x18`
  rows, then the client reset while packet 31 was being written. No
  `0000c802000000000000` selector was observed and the final screen was
  `porpoise`. Treat this as a partial-admission result for the 20ms burst,
  not a semantic negative for the full 84-row state slice. The next Xander
  probe is a paced or split all-84 replay, or a replay-compatibility path that
  reaches the captured `post-id-0x08-52+` timing.
- Live Xander paced follow-ups then tested the same all-84 bundle with a
  150ms row delay. `.d1/runlogs/xander-state-window84-paced150-20260618/`
  used `post-id-0x08-from-40`, but selected-account stalled at context `27`
  before the trigger; no push plan was built, so this is an invalid
  replay-branch stall. `.d1/runlogs/xander-state-window84-paced150-from27-20260618/`
  lowered the trigger to `post-id-0x08-from-27`; the server built the
  84-packet plan and sent 17 token-rewritten rows, then the client reset while
  packet 18 was being written. Packet 18 would have been the frame `77275`,
  ctx `156`, kind-`0x05`, payload-len-`82` row. No
  `0000c802000000000000` selector was observed and the final screen was
  `porpoise`. Treat this as another partial-admission boundary; the next
  useful all-84 probe should split/chunk the bundle or reach captured timing,
  not just repeat a simple paced burst.
- Live Xander split-control follow-ups then used `per-trigger` cadence for
  the same all-84 bundle. Both
  `.d1/runlogs/xander-state-window84-pertrigger-from40-20260618/` and
  `.d1/runlogs/xander-state-window84-pertrigger-from27-20260618/` built the
  84-row plan and sent exactly the first 17 token-rewritten rows, with no
  write failure, no client read failure, and no
  `0000c802000000000000` selector. In both runs the selected-account branch
  ended naturally at the short terminal kind-`0x15` row before packet 18 could
  be emitted. The next useful Xander probe is not another simple
  `per-trigger` or paced variant; it needs either early multi-row
  chunks/suffix isolation, or replay compatibility that keeps the live
  selected-account request stream beyond the terminal short `0x15`.
- Live Xander suffix isolation
  `.d1/runlogs/xander-state-window84-suffix15-pertrigger-from27-20260618/`
  started the same bundle at captured frame `77275`/ctx `153`, so old all-84
  packet 18 became pushed row 4. The server sent all 20 suffix rows
  (`push_index=20`, `push_count=20`), including old packet 18 and the two
  large kind-`0x18` rows, with no push write failure and no
  `0000c802000000000000` selector. The client later reset to `porpoise`, but
  only after the full suffix was admitted. This rules out old packet 18 as an
  individually toxic row; remaining Xander probes should isolate later
  suffixes or solve the replay timing/branch divergence.
- Live Xander chunked all-84 follow-up
  `.d1/runlogs/xander-state-window84-chunk5-twostep-20260618/` fixed two
  invalid setup attempts and proved `chunk:5` fires on the real activity
  selected-account stream. The server built the full 84-row plan at
  `post-id-0x08-from-27` and logged 22 token-rewritten selected-account
  `0x09` pushes before the next write failed with `broken pipe`; the session
  summary shows `push_index=20`, `push_count=84` because the failing five-row
  chunk was not committed complete. No `0000c802000000000000` Xander selector
  was observed. This crosses the old 17-row boundary but does not complete the
  all-84 replay. Follow-up extraction pins the boundary more tightly: live
  seq `45`/`46` wrote all-84 rows `#021`/`#022`, and seq `47` failed before
  row `#023` could be logged. Row `#023` is kind `0x02`, body len `5`, tail
  `a164000000`.
- Live row-`#023` solo probe
  `.d1/runlogs/xander-state-window84-row23-solo-20260618/` then sent that
  row by itself on the Tower activity selected-account connection. The push
  was token-rewritten and logged with `push_index=1 push_count=1`; there was
  no write-side broken pipe for the solo row. The client later reset to
  `porpoise`, so row `#023` is admissible by itself but not enough for a
  stable Tower/Xander state. The next focused probe is rows `#023..#025`
  together before returning to later suffix windows.
- Live rows-`#023..#025` probe
  `.d1/runlogs/xander-state-window84-row23-25-20260618/` then sent the
  immediate three-row boundary bundle on the Tower activity selected-account
  connection. The rows are kind `0x02`/body len `5`/tail `a164000000`,
  kind `0x05`/body len `59`/tail `0000000a5060000cbe00`, and
  kind `0x1d`/body len `4`/tail `80000010`. The server sent all three
  token-rewritten pushes (`push_index=3`, `push_count=3`) with no write-side
  broken pipe. The client then continued through `0x0f` selected-account
  polls, sent the terminal short kind-`0x15` request
  (`body=000000`, trailer `00ee0000`), reset by peer, and showed
  `porpoise`. No `0000c802000000000000` Xander selector appeared. This
  makes rows `#023..#025` an admitted mini-bundle, not the remaining
  transport boundary; next probes should move to later suffix windows or a
  captured-timing replay path.
- Live Xander suffix isolation
  `.d1/runlogs/xander-state-window84-suffix35-57-pertrigger-20260618/`
  then sent all 23 rows from the prepared all-84 suffix window `#035..#057`
  on the Tower activity selected-account connection. All rows are kind
  `0x05`; the server built `push_count=23`, sent every token-rewritten
  selected-account `0x09` push (`push_index=23`, `push_count=23`), and then
  the client reset to `porpoise`. No
  `0000c802000000000000` Xander selector appeared. This makes the mid-window
  `#035..#057` suffix admissible but still insufficient for visible Xander
  state at early replay timing; remaining Xander probes should target the
  late `#058..#084` suffix or solve captured-timing replay divergence.
- Live Xander suffix isolation
  `.d1/runlogs/xander-state-window84-suffix58-84-pertrigger-20260618/`
  then sent all 27 late suffix rows from the same all-84 window, including the
  strict 17-row pre-Xander lookback `#068..#084` and final frame `79684` tail
  `029418000347e0`. The server built `push_count=27`, sent every
  token-rewritten selected-account `0x09` push (`push_index=27`,
  `push_count=27`), and the client again ended at `porpoise` without emitting
  the unique `0000c802000000000000` Xander selector. This exhausts the simple
  suffix/admission probes for the practical all-84 bands; the next Xander path
  should be captured-timing replay compatibility or actual Tower world-state
  decoding, not another unchanged suffix replay.
- `tools/analyze_selected_account_offers.py --table` now gives a compact
  offer-branch classifier. In the primary capture, Xander is the only
  offer-tail branch with request len `23`, trailer `00010450`, and suffix
  `000000c80200000000000000`; its immediate predecessor is frame `79684`,
  kind `0x05`, len `62`, sha `bedcd8fe`, `word@0x08 = 0x86c0a00b`,
  `word@0x0c = 0xc000000f`, and its materializer is frame `79696`, len
  `1701`, sha `8519d66a`, header family `05401d16/40aff800`. This is a
  deterministic classifier for the Xander offer path, but not yet the original
  Tower overhead marker bit or a server-side visible toggle proof.
- `tools/analyze_selected_account_state_rows.py --show-next-client` now ties
  candidate state rows to the following client branch. In the strict Xander
  lookback, only three rows have same-connection client requests within
  500 ms: frame `79413` and frame `79542` lead to ordinary `0x0f` polls, while
  frame `79684` leads 25.2 ms later to the unique `0x15/c802` Xander offer
  selector. This narrows the pre-selector candidate to the exact `bedcd8fe`
  row and its late field deltas, while proving `86c0a00b` alone is not the
  affordance bit.
- `tools/analyze_selected_account_state_rows.py` now supports `--traffic-root`.
  A recursive corpus check for selected-account kind `0x05`, body len `62`,
  and body bytes `86c0a00b` finds the exact Xander pre-selector row class only
  in `captures/ps3/traffic/20260616-161919`; every other durable decrypted
  BAP JSONL under `captures/ps3/traffic` has zero matching rows. This upgrades
  `86c0a00b`/`body+0x24=0x20000082` from a same-window lead to a
  corpus-unique Xander-state signature, but prior live injections still make it
  an unproven affordance toggle rather than a checked NPC-state deliverable.
- `tools/analyze_selected_account_offers.py` now also accepts
  `--traffic-root` and can append the static kind-`0x05` descriptor decode via
  `--elf`. A corpus offer-tail scan keeps Xander unique: it is the only
  offer-tail branch with request suffix `000000c80200000000000000`,
  materializer family `0x05401d16/0x40aff800`, and an immediate kind-`0x05`,
  len-`62` predecessor whose `body+0x24=0x20000082` resolves to `actions`
  descriptor index `0x82`. Other offer-tail branches use different request
  suffixes and different or unresolved predecessor descriptors, so this is a
  strong Xander offer-path signature, not a decoded general NPC marker bit.
- `tools/analyze_selected_account_offers.py --family-summary` now makes that
  corpus contrast readable without the full TSV table. The focused Tower
  window reduces to one Xander offer-tail group:
  `req_len=23/trailer=00010450/suffix=000000c80200000000000000`,
  predecessor `fo79684 ctx222 kind=0x05 len=62 sha=bedcd8fe`,
  descriptor `index=0x82/actions`, and response
  `fo79696 ctx223 len=1701 sha=8519d66a family=0x05401d16/0x40aff800`.
  The broader corpus still has other offer-tail groups, but none share that
  combined selector/predecessor/materializer signature.
- `tools/analyze_xander_offer_state_delta.py --occurrence-report` now makes
  the final Xander pre-selector row stricter than the earlier
  `86c0a00b`/descriptor-index lead. In the focused `17:10:00..17:14:30`
  Tower window, `previous_w2c=20da0575`, the exact final-row tail
  `0800000000029418000347e0`, the client selector suffix
  `000000c80200000000000000`, and the Xander offer materializer header/tail
  anchors each appear exactly once. The materializer family
  `05401d16/40aff800` still appears four times, so the unique proof is the
  final pre-selector row plus branch/materializer chain, not the family alone.
- The descriptor-index `0x82` sequence has three same-sized rows before
  Xander. Immediate unfiltered next-client checks show frame `79358` has no
  selected-account request within 500 ms, frame `79542` is followed by an
  ordinary `0x0f` poll after 24.5 ms, and only frame `79684` is followed by
  the long `0x15/c802` selector after 25.2 ms. Treat `79542` as same-class
  context and `79684` as the final pre-selector state; a filtered multi-second
  `next 0x15` scan can otherwise over-associate `79542` with the later branch.
- The cutscene packet-only negative control has now been live-tested on the
  stable Tower replay baseline. Injecting the Moon cutscene-time
  selected-account `0x09` status row from `20260616-172247` frame `459` at live
  activity trigger `post-id-0x08-39` sent successfully with token rewrite, but
  did not start a Moon fly-in or arbitrary cutscene. The client stayed in the
  normal ship/loading path and later hit `porpoise`.
- The remaining work is protocol resolution and live server demonstration, not
  checklist definition.

## Current Findings

### Quest State

- The Quest UI/progression path is tied to selected-character p4 pushes on
  `0xeb4b8439/0x200000000ef35ec8` plus `0x0eb6ac38/<runtime-key>` rows.
  Active quest state is represented by a bit-packed compact-kind/runtime-key
  reference in `eb4b8439`; the runtime row then carries the keyed state.
- Array-aware selected-row decode maps those references to
  `0x80801743 -> 0x80801714 root.0.3`. Field `root.0.3.0` is a
  count/high-water-like `u32` value, and `root.0.3.1` is a 320-slot
  array-wrapper (`0x8080547d`) of `0x808016e0` entries. Each entry can carry
  `entry.0` compact kind, `entry.1` runtime key, and `entry.2..4` metadata
  counters/indices. Empty slots still consume five presence bits.
- Quest accept/progression actions observed so far use generated request token
  `0x0388`. For Xander at `17:14:04.663`, the client sends payload
  `038887800180007fffffff00`; the server replies with p4 seq `0x161`, selected
  child `eb4b8439` len `4361`, and runtime row
  `0x0eb6ac38/0x60000019d5b18973` len `155`.
  That selected delta contains the Xander row as `root.0.3.1[282]`, with raw
  compact kind `0x972c`, runtime key `0x60000019d5b18973`, `entry.2 = 1`,
  and `entry.3 = 92`. The `entry.1` presence bit is at `0x5b9`, and the
  64-bit key value starts at `0x5ba`.
- The quest-progression log point at `16:27:17.045` sends `0x0388` payload
  `038889802380007fffffff00`; the reply tombstones runtime key
  `0x60000019d5b1808f`, updates `0x60000019d42416a9`, creates
  `0x60000019d5a40af6`, and sends a large selected-character delta.
  The new row is referenced from `eb4b8439` as `root.0.3.1[278]`, with raw
  compact kind `0x98b5`, runtime key `0x60000019d5a40af6`, and
  `entry.3 = 61`. The sparse update for `0x60000019d42416a9` decodes only
  `root.4.0.{0,1,2}` as `5210/2000/2000`, making that the best current
  objective/progression counter candidate. The same progression values also
  appear in the selected-character delta under `root.0.8.1` entries: slot `3`
  carries `2000/2000/2000`, and slot `5` carries `5210/2000/2000`.
- Comparing the initial selected load in `20260616-161919` context `2`/sequence
  `0x3` with the Moon-unlocked initial load in `20260616-172247` context
  `2`/sequence `0x1af` shows the full `eb4b8439` blob carries the same
  compact-kind/runtime-key pattern, but not through the sparse schema path.
  `tools/summarize_selected_refs.py --raw-scan-runtime-keys` finds 20
  ref-like hits in the first snapshot and 45 in the later snapshot. The later
  snapshot carries the quest-like cluster
  `0x98ba/0x60000019d5b19243`, `0x9775/0x60000019d5b19e1f`,
  `0x98c1/0x60000019d5b18597`, `0x97c2/0x60000019d5b19b57`,
  `0x972c/0x60000019d5b18973`, `0x98f3/0x60000019d5aac2d9`, and
  `0x9887/0x60000019d5b17f56` at bits `0xc60b..0xca49`. Xander's accepted row
  is the `0x972c` hit at bit `0xc8df`. This comparison is now reproducible
  with:

  ```sh
  python3 tools/analyze_quest_state_refs.py \
    captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
    captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
    --no-events
  ```
- The later full-snapshot quest-like cluster is contiguous in selected
  reference order and matches the known sparse slots: if Xander `0x972c` is
  slot `282`, then the cluster maps as `0x98ba` slot `278`, `0x9775` `279`,
  `0x98c1` `280`, `0x97c2` `281`, `0x972c` `282`, `0x98f3` `283`, and
  `0x9887` `284`. The failed diagnostic correctly targeted the `0x98f3`
  relative slot (`283`), so the next Black Garden attempt should consider
  whether the surrounding high-slot cluster or associated history fields are
  required, not only one sparse reference insertion into the earlier two-quest
  snapshot.
- Live cluster replacement gives a concrete rendered-card map for those slots:
  slot `278`/`0x98ba` renders `Nothing Left but the Fall / The Last Array`,
  slot `279`/`0x9775` renders `Patrols 101 / A Lay of the Land`,
  slot `280`/`0x98c1` renders `Legend of the Titan / Front Lines`,
  slot `281`/`0x97c2` renders `Path of the Striker / Slay Enemies`,
  slot `282`/`0x972c` renders `Bounty Hunter / Complete a Bounty`, and
  slot `284`/`0x9887` renders `Against the Hive / The Dark Beyond`. Replacing
  captured slot `283`/`0x98f3` with candidate `0x94b7` renders an empty-title
  card with objective text `Gloves of the Jade Rabbit`, so the current
  `0x94b7/0x188f` row is admitted by the Quest UI but is not a Black Garden
  identity proof.
- Appending support-family candidate slot `285`/`0x98d4` with runtime tail
  `0x1c3b` is also admitted and expands the Quest UI to `8/32`, but it does
  not show `The Black Garden`. The visible added main-grid card is
  `Crucible Forged / Staking a Claim`, making `0x98d4` an ordinary active
  quest candidate rather than the Black Garden runtime row.
- Consolidated observed runtime-to-readable mapping is now UI-derived and
  package-backed for the objective strings, but still not a solved package
  materialization table. The high-slot cluster maps as:
  `0x98ba -> Nothing Left but the Fall / The Last Array`
  (`The Last Array`: `0x80a615e4@0x34/0x76211e37`);
  `0x9775 -> Patrols 101 / A Lay of the Land`
  (`A Lay of the Land`: `0x80a60531@0x34/0xe414fc74`);
  `0x98c1 -> Legend of the Titan / Front Lines`
  (`Front Lines`: representative `0x80a604bf@0x34/0xcb0bc1a7`);
  `0x97c2 -> Path of the Striker / Slay Enemies`
  (`Slay Enemies`: representative `0x80a604b6@0x34/0x923483ac`);
  `0x972c -> Bounty Hunter / Complete a Bounty`
  (`Complete a Bounty`: `0x80a6048f@0x34/0x5363dcee`);
  and `0x9887 -> Against the Hive / The Dark Beyond`
  (`The Dark Beyond`: `0x80a61604@0x34/0x4a6b8e46`). The visible title
  strings in this cluster are weaker package keys because they share the
  repeated localized hash `0x9b331752` across many rows. This table is enough
  to name the observed active runtime IDs from the Quest UI, but it does not
  derive names from `.pkg` rows alone.
- QuickTag exact-text lookup over the merged package view maps several
  rendered objective strings to package rows, but the card titles are still
  bank/hash-ambiguous. `The Last Array` hits row `0x80a615e4` and global table
  `0x80a5e1b5`; `A Lay of the Land` hits `0x80a60531` and `0x80a5e9a5`;
  `Complete a Bounty` hits only `0x80a6048f`; `The Dark Beyond` hits
  `0x80a61604`, `0x80a584a5`, and global table `0x80a5e1b5`. `Front Lines`
  and `Slay Enemies` each have six exact hits. The high-level titles
  `Nothing Left but the Fall`, `Patrols 101`, `Legend of the Titan`,
  `Path of the Striker`, `Bounty Hunter`, and `Against the Hive` each produce
  399 hits because they share localized hash `0x9b331752` across the same
  row set; do not use that hash alone as a readable-title-to-runtime mapping.
  `Gloves of the Jade Rabbit` has zero exact package hits in the same scan.
- QuickTag `static_item_name` graph walks from the active support tags do not
  close the readable-name mapping. Depths `0` and `1` emit no localized rows;
  depth `2` reaches only generic/shared labels such as `Space Bucks`, `Light`,
  blank space, locations, controls, weapon types, and `Hard`; depth `3` is too
  broad and can reach Black Garden dialogue from unrelated active tags such as
  `0x80aa9775`. Treat static string walking as a negative for direct
  support-row-to-title mapping, not as evidence that `0x9775` is Black Garden.
- Direct byte scans of those seven later quest-like runtime row bodies find no
  big- or little-endian occurrences of Black Garden's current package/title
  anchors (`0x01da0000`, `0x000001da`, `0x80a616cb`, `0x55f93db5`,
  `0x679f807e`, `0x8639835c`) or activity anchors (`0x80d00005`,
  `0x80d000a4`). The runtime mapping still is not an obvious copied package
  ID/hash inside the row body.
- Local package string lookup maps readable quest/mission names:
  `The Black Garden` appears in the merged package set as string row
  `0x80a580dd` (`ps3_investment_globals_012c_5.pkg`, type `0x80`, ref
  `0x810608f3`). QuickTag resolves title hash `0x55f93db5` and description
  hash `0x679f807e`. The compact manifest/list row `0x810608f3` points at
  `0x80a580dd` and sibling lows `0x0b70..0x0b75`; rows `0x80a58447` and
  `0x80a5e920` contain the Black Garden title/description hashes.
- Direct package metadata now follows that readable graph one hop deeper:
  `0x810608f3` contains the exact sibling bundle
  `00dd 0b70 0b71 0b72 0b73 0b74 0b75`. Sibling rows
  `0x80a58b70/0x80a58b71` are `0x80802070` rows, `0x80a58b72/0x80a58b73`
  forward to `0x80a58b74/0x80a58b75`, and shared-manifest siblings
  `0x81060b70/71/73/74` are referenced by nearby presentation rows
  `0x80a58340..0x80a58343`. None of those rows has appeared as an observed
  selected-character compact kind or as an immediate child of the observed
  Moon/right-only `0x80aa98b5` support row.
- QuickTag title search and `0x01xx0000` package scans identify the mission
  presentation/state family IDs for known titles. Captured `Nothing Left but
  the Fall` uses package family `0x01ec`: title rows
  `0x80a60555..0x80a60557` and `0x80a615de`, plus state/progression-looking
  `0x80801806` rows `0x80a60f5b`, `0x80a61463`, `0x80a61493`,
  `0x80a614a0`, and `0x80a61ba6`. `The Black Garden` uses package family
  `0x01da`: title rows `0x80a60589`, `0x80a6058e..0x80a60590`,
  `0x80a60594..0x80a60595`, `0x80a61643`, and `0x80a616c5..0x80a616cb`,
  plus `0x80801806` rows `0x80a61334`, `0x80a61346`, and `0x80a61769`.
  The title rows share the same `0x80803484` layout; the readable Black Garden
  title row is `0x80a616cb` with title hash `0x8639835c`, while the global
  title table `0x80a5e1b5` carries the canonical title/description pair
  `0x55f93db5` / `0x679f807e`.
- The package-side activity anchor for the Black Garden mission is
  `act_mars_m07_lowergarden` in
  `ps3_mars_activities_activityo_0280_5.pkg`: activity row `0x80d00005`,
  scenario client row `0x80d000a4`, and shared Mars spaceflight rows
  `0x80d00161..0x80d00163`. These names identify the mission/activity
  content, but none of those full package tags or low words has appeared as a
  selected-character `0x0eb6ac38.root.3` compact kind.
- Do not treat the runtime row field currently called `raw_item_kind` as a
  direct package tag for quest rows. Example: Xander's `0x972c` field makes
  `0x80aa972c`, but that tag extracts as RIFX/WAVE audio, not a quest.
- The observed `0x97xx/0x98xx` compact-kind cluster is real runtime state but
  still package-classifies as support content, not readable quest definitions:
  `0x80aa98b5`, `0x80aa98ba`, and `0x80aa98c1` are `0x80801b4c` rows of size
  `0x198`; `0x80aa98f3` is a larger `0x80801b4c` variant of size `0x2c2`;
  `0x80aa97c2` forwards to a globals support row; `0x80aa9775` is a broad
  generic row class; and `0x80aa972c` is audio. QuickTag
  `static_item_name` over the `0x98b5/0x98ba/0x98c1/0x98f3` rows emits no
  localized string rows.
- Exact package-row scans found a real support-table bridge for the known
  captured title family, but not yet for Black Garden. Across 1,122 extracted
  destination-unlock support rows, `0x01ec` (`Nothing Left but the Fall`)
  appears in `0x80aa9731`, `0x80aa9732`, `0x80aa97f8`, and `0x80aa9828`.
  Those raw kinds (`0x9731`, `0x9732`, `0x97f8`, `0x9828`) do not appear as
  selected-character refs in either the initial `20260616-161919` context `2`
  load snapshot or the later Moon-unlocked `20260616-172247` context `2`
  snapshot. The same extracted-row corpus has zero exact hits for Black
  Garden family/tag/hash/activity anchors (`0x01da`, the extracted
  `0x80a6...` title/progression rows, `0x55f93db5`, `0x679f807e`,
  `0x8639835c`, `0x80d00005`, `0x80d000a4`, `0x80d00161..0x80d00163`).
  Treat this as a package-side support-table clue, not a proven wire selector.
- A broader merged-package scan found a stronger Black Garden support-row
  candidate outside that earlier extracted corpus: `0x80aa94b7` is a
  `ref=0x80801b4c` row, the same class as observed active compact-kind
  package rows `0x80aa98b5`, `0x80aa98ba`, `0x80aa98c1`, and
  `0x80aa98f3`. `0x80aa94b7` carries Black Garden family word
  `0x000001da` at offsets `0x0c` and `0x70`; the observed active
  `0x80aa98f3` row carries `0x00000242` at those same offsets, while
  `0x80aa98b5/98ba/98c1` carry `0x00000118`. Candidate raw kinds
  `0x8e07` and `0x94b7` do not appear in the two selected-character full
  snapshots, and one-hop child refs from `0x80aa94b7` do not directly contain
  the readable Black Garden title/hash/activity anchors. Treat `0x94b7` as the
  best current package-side support-row candidate, not a proven live runtime
  selector.
- A workspace-local scan of extracted `ref=0x80801b4c` rows strengthens that
  package-side candidate: among 307 unique support tags, the only row with
  Black Garden family `0x01da` at the same fixed offsets used by observed
  active support rows is `0x80aa94b7` (`w0c=0x01da`, `w70=0x01da`, len
  `0x25a`). The analogous observed groups are family `0x0118`/len `0x198`
  with 162 tags and family `0x0242`/len `0x2c2` with 81 tags.
- Direct `0x0eb6ac38` child-body parsing around the captured
  `Nothing Left...` progression, then across all `0x0eb6ac38` children in
  the two main captures, found no byte-aligned `0x01ec`, `0x0242`, or
  `0x01da` family words. The package family/support ID is therefore not
  simply copied into the runtime row body; the server still needs the
  client/runtime mapping from package family `0x01da` to the generated compact
  kind/body that should appear in selected-character `root.0.3.1`.
- The 155-byte quest-like `0x0eb6ac38` runtime rows have a second unresolved
  per-kind selector outside the decoded schema walk. The schema-visible
  runtime key is at bit `0x1` and `root.3` compact kind is at bit `0xd9`, but
  rewriting only those fields between captured rows leaves bytes `0x6b..0x6c`
  mismatched. That residual selector is stable per observed kind
  (`0x98b5 -> 0x1b3b`, `0x98f3 -> 0x1d8b`, `0x972c -> 0x0d93`,
  `0x9887 -> 0x1974`, etc.). Extracted package-row scans have not yet found a
  bridge for deriving the corresponding selector for Black Garden candidate
  kind `0x94b7`.
- The first reproducible bridge candidate for that residual selector is now
  the two-part `0x80801b4c` support-row layout. `tools/analyze_quest_tail_selectors.py`
  derives observed active kind `0x98f3`'s captured tail `0x1d8b` from support
  row `0x80aa98f3` words `+0x34 = 0x01b00002` and
  `+0x48 = 0x0200000b` as
  `(((0x01b0 + 0x0200 + 1) << 3) | (0x000b & 7))`. Applying the same
  diagnostic relation to Black Garden candidate support row `0x80aa94b7`
  (`+0x34 = 0x01600002`, `+0x48 = 0x01b00007`) gives tail candidate
  `0x188f`. This is stronger than a blind clone but still needs a live
  selected-character/Quest UI proof or an active Black Garden capture.
- The runnable Black Garden diagnostic row is now explicit in
  `internal/bap/quest_black_garden.go`: runtime key
  `0x60000019d5b194b7`, selected raw kind `0x94b7`, runtime row tail
  `0x188f`, selected slot `283`, selected count `94`, and metadata
  `entry.2 = 1`, `entry.3 = 93`. The runtime row is a cloned 155-byte
  `0x98f3` quest-like template with only the embedded key, `root.3`
  compact kind, and tail selector rewritten. Unit tests verify the resulting
  resource list parses and contains the expected selected/reference fields.
  The selected slot was corrected from the original diagnostic slot `279` to
  match the observed sparse `0x98f3` shape: count `94`, slot `283`, metadata
  `1,93,-`.
- The diagnostic mode can now be parameterized without changing code by using
  a mode query suffix such as
  `black-garden-quest-diagnostic?tail=0x188b&meta=1,93,0`. Supported keys are
  `key`, `kind`, `tail`, `slot`, `count`, `meta`, and `cluster`. Cluster
  values are `observed` for the captured Moon-unlocked high-slot cluster and
  `replace-98f3` for the same cluster with slot `283` replaced by the
  candidate Black Garden row. This keeps follow-up probes narrow: the default
  mode is still the failed `0x94b7/0x188f`, `slot=283`, `meta=1,93,-` tuple.
  The first two narrow variants have now also failed live: explicit
  `meta=1,93,0` and `tail=0x188b&meta=1,93,0` both still render the Jade
  Rabbit card. `cluster=replace-98f3&meta=1,93,0` also failed live as a Black
  Garden proof: it admitted the coherent high-slot cluster, but the slot-`283`
  replacement rendered `Gloves of the Jade Rabbit`, while the captured cluster
  rows rendered as `Nothing Left but the Fall`, `Patrols 101`,
  `Legend of the Titan`, `Path of the Striker`, `Bounty Hunter`, and
  `Against the Hive`.
- The earlier live diagnostic run in
  `.d1/runlogs/black-garden-diagnostic-20260618-014904/` confirms transport and
  encoding but rejects the old slot-`279` tuple as sufficient for visible Quest
  UI admission:
  context `65`, seq `0x107`, runtime kind `0x94b7`, tail `0x188f`, selected
  slot `279`, count `94`, metadata `1,93,-`; the client stayed connected but
  did not add a visible Black Garden card.
- The corrected slot-`283` run in
  `.d1/runlogs/black-garden-diagnostic-slot283-20260618-030934/` changes that
  result from transport-only to a real Quest UI admission proof, but still not
  a Black Garden proof. The pushed selected-reference delta was context `64`,
  seq `0x107`, count `94`, slot `283`, kind `0x94b7`, key
  `0x60000019d5b194b7`, metadata `1,93,-`; the Quest page changed from
  `2/32` to `3/32`. The newly admitted card rendered an empty title area with
  objective text `Gloves of the Jade Rabbit`, not `The Black Garden`.
  Interpretation: the selected-reference shape and resource-list push are
  accepted, but the `0x94b7/0x188f` runtime tuple plus slot-`283` selected
  metadata resolves to the wrong quest. Decoding with schema handle
  `0x80801732` shows the pushed row differs from the source `0x98f3` body in
  the expected decoded fields (`root.0` key and `root.3` kind), with the tail
  selector as the remaining known rewritten field. The next Black Garden
  attempt needs a different compact kind/tail, selected slot/metadata tuple,
  or an observed active Black Garden row; repeating the current packet is not
  useful.
- `tools/analyze_runtime_row_templates.py` now proves the failed live
  `0x94b7/0x188f` runtime row normalized into the main observed quest-like
  template group. Across the two June 16 captures, 25 non-default-tail
  155-byte runtime rows collapse into three templates after normalizing
  embedded key, compact kind, and tail selector: 22 rows share the main quest
  template; `0x9887` has ten extra differing bytes after the tail; and
  `0x98b7` has two. Including the live diagnostic trace adds `0x94b7/0x188f`
  to the main template group. Therefore the live negative is no longer best
  explained by an arbitrary missed runtime-body field in the common template;
  the remaining blockers are candidate compact-kind/tail admissibility,
  selected-reference slot/count/metadata, or missing surrounding
  selected-character history/notification state.
- Re-running that grouping with the two later live parameter probes adds both
  `0x94b7/0x188f` and `0x94b7/0x188b` to the same normalized group as captured
  `0x98f3/0x1d8b`. A scan of all durable decrypted PS3 BAP captures found no
  observed `0x94b7`, `0x94b6`, `0x94b8`, or `0x8e07` quest-like runtime rows,
  so current evidence still lacks a true active Black Garden runtime row.
- A merged base/update package pass in
  `.d1/runlogs/black-garden-jade-package-20260618/` re-extracted the
  `0x80aa94a3` sibling table and all `0x80aa94b6..94c6` children with the
  Docker/Oodle path. It confirms `0x80aa94b7` is still the only child carrying
  Black Garden family `0x000001da`, and its two-part support-row relation
  still derives tail `0x188f`. QuickTag over the merged view resolves
  `The Black Garden` only at title rows `0x80a616cb` and `0x80a5e1b5`, finds
  no exact `Jade Rabbit`/`Gloves` localized strings, and static name scans of
  `0x80aa94b7`/`0x80aa98f3` at depth 0 emit no localized strings. The wrong
  live card is therefore not explained by a direct localized title on the
  support child; it points back to runtime identity, tail low bits,
  selected-reference metadata, or missing state.
- Parent-table extraction changes how that negative should be read. Observed
  active support rows `0x80aa98b5` and `0x80aa98f3` are both listed under
  parent `0x80aa9895`, a `0x80801b37` flat run of 81 consecutive support tags
  from `0x80aa98a5` through `0x80aa98f5`. By contrast, Black Garden candidate
  `0x80aa94b7` is referenced by parent `0x80aa94a3`, a `0x80801ab5` table of
  60 fixed `0x24`-byte records where `0x80aa94b7` appears as a three-record
  group. That makes the failed live packet a negative for "single cloned
  `0x98f3`-shaped row plus selected reference", not a negative for the broader
  Black Garden support-table path.
- A later schema cross-check changes the `0x80801ab5` control interpretation:
  local Charm source labels it as D1 `SEntityModel/B51A8080`, not as a quest
  parent/materialization class. Known observed inventory kinds `0x954b` and
  `0x954f` do appear in another `SEntityModel` row (`0x80aa9530`), so these
  rows can co-occur with observed runtime kinds, but the parent-record columns
  should not be copied or promoted as quest runtime metadata. `0x94b7` remains
  the best package-side Black Garden support clue because it is the only
  `0x80aa94b6..94c6` child with family word `0x000001da`, not because its
  `SEntityModel` parent proves a runtime identity.
- `tools/analyze_pkg_record_runtime_links.py` now compares parent-table
  records against observed BAP runtime rows and sparse selected-reference
  entries. In the two June 16 captures, `0x94b7` has no runtime rows and no
  sparse selected refs. Control kinds `0x954b` and `0x954f` do have observed
  runtime rows and sparse selected refs, but after filtering generic small
  words and `0x0020000x` flags, their distinctive `0x80801ab5` record words
  do not appear in the 155-byte runtime row bodies or selected slot/metadata
  values. This weakens the idea that the Black Garden parent-table record
  columns can be copied directly into `0x0eb6ac38` or `eb4b8439`; the missing
  state is likely an indirect package/materialized-state relation.
- The same parent-table/runtime-link check now supports `--traffic-root` and
  has been widened across all 22 decrypted BAP captures under
  `captures/ps3/traffic` (`625` parsed `0x0eb6ac38` runtime rows and `113`
  sparse selected refs). Parent-table siblings `0x94b6`, `0x94b7`,
  `0x94b8`, and `0x94b9` have zero runtime rows and zero sparse selected refs
  across that full durable set. The calibrated `0x80aa9530` control still
  finds observed `0x954b` (`15` rows) and `0x954f` (`2` rows), and after
  filtering small constants (`<= 0xff`) plus `0x0020000x` flags, still has no
  distinctive parent-record word hits in runtime bodies or selected metadata.
  This makes the absence of `0x94b7` evidence stronger while also confirming
  that even observed `0x80801ab5` child kinds do not expose a direct
  parent-record-to-runtime copy rule.
- A parent-reference contrast weakens direct-active-quest confidence for
  `0x94b7` even though it keeps the package-side Black Garden support lead
  visible. In the current local extracts, observed active quest support tags
  `0x80aa98b5`, `0x80aa98ba`, `0x80aa98c1`, and `0x80aa98f3` are referenced
  from flat-list parent `0x80aa9895/ref=0x80801b37`; `0x80aa972c` is
  referenced from small parent `0x80aa9701/ref=0x8080080a`. The Black Garden
  lead appears in the `0x80aa94a3/ref=0x80801ab5` entity-model table, which is
  weaker evidence than a quest/materialization parent. Treat it as package
  context only, not as permission to keep pushing direct `0x94b7/0x188f`
  active-quest rows.
- The synthesis table now makes that contrast reproducible in one command.
  `tools/analyze_quest_support_mapping.py` reports for `0x94b7`: no selected
  refs, no runtime rows, support row `0x80aa94b7/ref=0x80801b4c`, family words
  `w0c/w70=0x000001da`, tail candidate `0x188f`, and three record-table
  memberships under `0x80aa94a3/ref=0x80801ab5`. By comparison, observed
  active support rows `0x98b5`, `0x98ba`, `0x98c1`, and `0x98f3` all have
  selected/runtime evidence and flat-parent `0x80aa9895/ref=0x80801b37`
  membership. This is a stronger "do not repeat direct 0x94b7 push" result,
  not a Black Garden runtime identity solution.
- `tools/analyze_quest_support_mapping.py` now supports `--traffic-root`, and
  a recursive rerun over `captures/ps3/traffic` reproduces the same split:
  `0x94b7` has package support and parent-table evidence but still no selected
  refs or runtime rows anywhere in the durable decrypted BAP corpus, while the
  observed active controls retain selected/runtime evidence. This makes the
  absence of an active Black Garden runtime identity easier to verify, but it
  does not close the add/progression deliverables.
- Corrected synthesis rerun path: include package rows from
  `.d1/runlogs/black-garden-jade-package-20260618/rows-merged` and
  `.d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617`, plus
  parent tables from `.d1/quest-analysis/support-parent-tables-20260618`.
  That reproduces the full support-row column: `0x94b7` remains package-backed
  but runtime-unobserved, while the active controls keep selected/runtime
  evidence. No new direct Black Garden push candidate surfaced.
- A broader exact-reference bridge scan across 1,247 extracted package rows in
  `.d1/runlogs/destination-unlock` and `.d1/quest-analysis` also found no row
  that connects Black Garden title/activity anchors or `0x80aa94b7` to the
  observed active runtime-support parent `0x80aa9895` or active tags
  `0x80aa98b5`/`0x80aa98f3`. Hits remain split by role: `0x80aa94b7`
  carries the Black Garden family word, title/global rows carry
  `0x80a616cb`/`0x80a5e1b5` and title hashes, and `0x80aa9895` carries the
  observed active support tags. This strengthens the current negative that the
  missing Black Garden runtime identity is not one more exact 32-bit package
  reference away in the extracted corpus.
- A wider recheck over 1,274 extracted rows under `.d1/quest-analysis`,
  `.d1/runlogs/black-garden-jade-package-20260618`, and
  `.d1/runlogs/destination-unlock` produced the same split. The scan found
  Black Garden title/family rows, the `0x80aa94b7` support lead, and active
  `0x80aa9895 -> 0x80aa98f3` parent evidence, but no row containing a credible
  exact bridge between those groups. Extra `0x01da` hits such as
  `0x80aa8e07`, `0x80d001d8`, and `0x80d001da` remain package
  activity/support-family evidence, not observed active quest runtime
  selectors.
- A follow-up aligned 16-bit package scan also failed to produce a credible
  bridge. The only apparent active/Black Garden overlap worth inspecting was
  row `0x80a5fa9a/ref=0x8080189f`, but the surrounding words show `0x01da`
  as part of a hash/ordinal sequence (`... 0x01da0000 ...`) and `0x98f3` as
  the low half of hash word `0x61f298f3`, not as runtime support tags. The
  short-word path is therefore closed for the current extracted package corpus.
- `tools/summarize_localized_query_hits.py` now makes the saved QuickTag
  localized-name evidence compact and reproducible from `.d1` logs. Observed
  Quest-card objective strings have concrete package rows (`The Last Array`
  `0x80a615e4`, `A Lay of the Land` `0x80a60531`, `Complete a Bounty`
  `0x80a6048f`, `The Dark Beyond` `0x80a61604`/`0x80a584a5`), while
  `The Black Garden` resolves to package title row `0x80a616cb` and global
  table `0x80a5e1b5`. The active runtime mapping remains incomplete because
  no observed selected-character row maps Black Garden's package title/support
  evidence to a real compact kind/body/tail tuple.
- Docker-backed QuickTag rechecks over the hard-linked merged package set keep
  the same split. `find_localized_values` resolves `The Black Garden` only to
  `0x80a616cb`/`0x80a5e1b5`, and still reports zero exact hits for
  `Gloves of the Jade Rabbit`. A depth-3 `static_item_name` walk from
  `0x80aa94b7` emits many generic destination/UI localized rows but no
  `The Black Garden` title hashes (`0x8639835c` or `0x55f93db5`), so the
  package graph still does not bridge the support child to the readable title.
- The reverse QuickTag walk from readable title row `0x80a616cb` confirms the
  package side more strongly: `The Black Garden` is a `Quest Step`/`Quest` row
  in family `0x01da0000`, and the depth-2 title graph includes the surrounding
  Black Garden quest-chain rows (`The Awoken`, `A Stranger's Call`,
  `Eye of a Gatelord`, `A Key Awaits`, `Exclusion Zone`,
  `The Garden's Spire`, and `The Black Garden`). A depth-3 title-side filter
  for `80aa94xx`/`80aa98xx`/nearby runtime-support tags still finds no
  support-row hits after `903390` scanned tags, and an extracted-row
  co-occurrence scan requiring both title/family anchors and support tags found
  `cooccurrence_rows=0`. This makes the readable quest package mapping firmer,
  but the selected-character runtime ID/body/tail for Black Garden remains
  unresolved.
- Same-reference metadata plus Charm schema labels confirm `0x80801ab5` is a
  D1 entity-model row class, not the runtime support-row class or a solved
  quest parent class. `tag_meta --same-reference` for `0x80aa94a3` returns
  129 `0x80aa` rows / 128 unique rows, while observed active runtime-support
  tags `0x80aa98b5`, `0x80aa98f3`, `0x80aa972c`, and candidate child
  `0x80aa94b7` are absent from that same-reference set. In the current
  extracted corpus, the only `0x80801ab5` rows are `0x80aa94a3`,
  `0x80aa97a5`, and small `0x80aa9822`; this supports treating
  `0x80aa94a3` as local asset/model context rather than the missing
  package-to-runtime mapping.
- Extracting all 17 child rows referenced by `0x80aa94a3` (`0x80aa94b6`
  through `0x80aa94c6`) shows they are all `ref=0x80801b4c` support rows.
  `0x80aa94b7` is the only child with Black Garden family word
  `0x000001da` at fixed offsets `0x0c` and `0x70`, and it is a two-part row
  (`+0x04 = 2`) whose diagnostic tail relation gives `0x188f`. No child row
  contains the readable Black Garden title hashes or Mars activity tags
  directly. The all-sibling tail pass does produce diagnostic tail candidates
  for other two-part children (`0x94b9`, `0x94ba`, `0x94bb`, `0x94bc`, and
  `0x94c5`), but each carries a different `w0c/w70` family word, so these are
  not good adjacent Black Garden runtime candidates without new evidence.
- The same parent-table pass keeps two nearby candidates in separate classes:
  Xander/quest-accept kind `0x972c` is referenced by small parent
  `0x80aa9701` (`0x8080080a`, len `0x54`), while weaker candidate `0x8e07`
  is referenced by tiny parent `0x80aa8df6` (`0x80801c40`, len `0x24`) and
  appears tied to package/activity support content rather than the current
  selected-character quest runtime row class.
- Follow-up tail-selector checks make `0x8e07` weaker still: its support row
  `0x80aa8e07/ref=0x80801b4c` has `w0c=0x0000014a`, `w70=0x00000000`, no
  two-part diagnostic tail candidate, and only a direct `0x01da` hit at
  payload offset `0x0`. By contrast, `0x80aa94b7` keeps the fixed
  `w0c/w70=0x000001da` family layout and tail candidate `0x188f`. Do not use
  `0x8e07` as the next active-quest runtime candidate without new evidence.
- Also do not treat Black Garden's string-row low word as a proven wire kind.
  Raw `0x80dd` resolves through the active item table as public hash
  `0x3c1c619b`/row `0x80a6081a`, not as the Black Garden string row. Raw
  `0x8447` and `0x8920` are likewise only weak low-word candidates from
  presentation rows, not observed quest runtime kinds.
- `tools/summarize_runtime_rows.py --traffic-root` now makes the runtime-row
  absence check direct. Across durable decrypted captures, `0x94b7` and
  weaker `0x8e07` have no `0x0eb6ac38` runtime rows. Nearby `0x94xx/0x95xx`
  runtime rows such as `0x94f5`, `0x954b`, `0x954f`, and `0x95ba` do exist,
  but they all group under tail `0xfffb` and focused support-child scanning
  finds no Black Garden package support rows for them. This keeps those rows
  as unrelated runtime noise, not adjacent Black Garden candidates.
- Destination/progression probes already covered the accepted
  `0x9700..0x9910` compact-kind neighborhood by cloning Moon-shaped runtime
  rows plus selected references. Those probes were accepted by the client but
  did not unlock additional Director destinations, which means the Black
  Garden add/progression work needs either the real runtime compact kind/row
  shape or an observed active-quest capture rather than a broad low-word sweep.
- Package-local metadata for `ps3_globals_0154_5.pkg` now narrows the active
  support-row band. Observed active controls sit under flat parent
  `0x80aa9895/ref=0x80801b37` in the `0x80aa98a5..0x80aa9946`
  `ref=0x80801b4c` bands: one-part `0x0118` rows of size `0x198`
  (`0x98a5..0x98da`, `0x98f6..0x992b`) and two-part `0x0242` rows of size
  `0x2c2` (`0x98db..0x98f5`, `0x992c..0x9946`). The current extracted active
  support corpus has no `0x01da` Black Garden-family row in that active
  parent band; `tools/analyze_pkg_support_child_rows.py --only-target-hits`
  now makes that absence check direct. Candidate
  `0x80aa94b7/ref=0x80801b4c` remains the best package-side Black Garden
  support lead (`w0c/w70=0x01da`, tail candidate `0x188f`), but it is outside
  the active flat-parent band, under `0x80aa94a3/ref=0x80801ab5`
  entity-model context, and still has no observed selected refs or runtime
  rows.
- `tools/analyze_pkg_support_parent_families.py` now makes that active-band
  contrast a single reproducible join. With the 1,593 extracted
  `ref=0x80801b4c` support rows, parent `0x80aa9895/ref=0x80801b37` reports
  one flat run of 81 children, `54` in family `0x0118` and `27` in family
  `0x0242`, with `0` hits for Black Garden family `0x01da`; the marked active
  controls `0x98b5/0x98ba/0x98c1/0x98f3` all live in that run. Parent
  `0x80aa94a3/ref=0x80801ab5` reports a record group with 17 unique support
  children and exactly one `0x01da` hit, `0x80aa94b7`, with tail candidate
  `0x188f`. A broader `--only-target-family` scan over current parent-table
  extracts also finds only `0x80aa94a3 -> 0x80aa94b7`. This makes the current
  `0x94b7` path a confirmed package-side/entity-model-side lead outside the
  active flat parent band, not a working Black Garden active-quest ID.
- A broader active-parent-class extraction now closes the obvious sibling-band
  route in the current merged package set. `tag_meta --same-reference` from
  active parent row `0x80aa9895` reports `643` same-`0x80801b37` rows; the
  relevant `0x80aa...` subset has `50` parent rows. Extracting those parents
  and using `tools/analyze_pkg_support_parent_tables.py --child-tags-only`
  yields `2,916` unique flat-run/record support children; extracting those
  children and rerunning the fixed-family join gives
  `support_rows=2916 parent_rows=50` with no printed `--only-target-family`
  groups for `0x01da`. A direct fixed-family scan over the same child rows
  also prints zero rows. Current evidence therefore has no Black Garden-family
  support child under any
  extracted `0x80aa.../ref=0x80801b37` active-parent-class row. This
  strengthens the conclusion that the Black Garden runtime identity is not a
  nearby sibling of the observed active support-parent class.
- `tools/analyze_pkg_support_parent_tables.py --only-target-hits` now makes the
  parent-table split reproducible over broad extracted-row directories without
  dumping unrelated rows. The focused target scan still finds only the known
  split: `0x80aa94b7` appears in `0x80aa94a3/ref=0x80801ab5` entity-model
  records, observed active tags `0x80aa98b5/98ba/98c1/98f3` appear in the
  `0x80aa9895/ref=0x80801b37` flat run, and weaker `0x80aa8e07` appears under
  `0x80aa8df6/ref=0x80801c40`. No scanned parent row connects the Black Garden
  support clue to the active flat-parent band.
- Extracting the Mars activity anchors closes the last simple row-graph gap
  without changing the runtime verdict. `tag_meta` over the merged package set
  extracts `0x80d00005` (`act_mars_m07_lowergarden`), `0x80d000a4`
  (`scenario_client`), and shared Mars spaceflight rows
  `0x80d00161..0x80d00163` from
  `ps3_mars_activities_activityo_0280_5.pkg`. Exact refs show only
  `0x80d00005 -> 0x80d000a4` and `0x80d00005 -> 0x80d0000a`, with
  `0x80d0000a` referencing the shared spaceflight rows. Including all of those
  activity rows as sources in `tools/analyze_pkg_row_graph.py` still finds zero
  directed, undirected, or unaligned paths to active support parent
  `0x80aa9895` or active tags `0x80aa98b5/98ba/98c1/98f3`. Treat the Mars
  rows as activity-content anchors, not as the missing selected-character
  Black Garden runtime mapping.

### Quest Notifications

- No isolated server-driven notification packet has been proven. The known
  `Nothing Left but the Fall` progression at `16:27:17.045` is created by the
  main BAP p4 resource-list bundle: tombstone
  `0x60000019d5b1808f`, sparse objective update
  `0x60000019d42416a9`, new runtime row
  `0x60000019d5a40af6` (`root.3 = 0x98b5`, tail selector `0x1b3b`), and a
  large selected-character `0xeb4b8439` delta. `tools/analyze_quest_state_refs.py`
  reproduces this as request context `99` and response context `24`, including
  objective tuple `5210/2000/2000`.
- That selected-character delta does more than append the
  `root.0.3.1[278]` reference. It also carries current notification/count
  candidates under `root.0.4.2[8..10]` and objective/progression values under
  `root.0.8.1[3] = 2000/2000/2000` and
  `root.0.8.1[5] = 5210/2000/2000`.
- The activity selected-account traffic immediately after the progression is
  probably an incident/acknowledgement, not the server-side trigger. At
  `16:27:17.579`, client kind `0x12` contains compact kind `0x98b5` at body
  offset `0xcc`, but not the new runtime key. The server's following kind
  `0x05` len `63` response contains neither the key nor kind. The later
  `16:27:40` level-up/upgrade notification uses a different selected-account
  kind `0x05` len `74` row and should not be conflated with quest progression.
- A cleaned-branch live orbit notification test can use the existing generic
  encrypted push surface instead of reintroducing the reverted exploratory
  mutation patch: `-bap-push-mode hex`, a keepalive or generated-ack trigger,
  and `-bap-push-hex 0x7b:<resource-list-payload-hex>`.
- `tools/extract_bap_push_hex.py --frame-order 1614` can derive the exact
  `-bap-push-hex` argument for the captured `Nothing Left...` p4 progression
  bundle.
- Live verification in `.d1/runlogs/quest-push-20260618-004836/` reached the
  Quest page in orbit using `tools/input_examples/select_titan_quests_page.yml`
  after tightening its orbit gate to the bottom-left `SET DESTINATION` prompt.
  At keepalive 45 the server sent the captured frame-1614 progression bundle as
  server-to-client BAP `0x7b`, local frame order `144`, context `61`, payload
  len `4929`, and payload sha256 prefix `b8ec9752276f1602`. The client replied
  with BAP `0xab` context `68` about 286 ms later and then disconnected with
  `porpoise`; screenshot `022-after-push.png` captures the error. This proves
  the push path and rejects the hypothesis that a stale cross-state p4
  progression bundle can be replayed verbatim as an orbit notification.
- Live verification in
  `.d1/runlogs/quest-push-initial-975b-seq107-20260618/` proves the
  state-coherent active-quest path. The captured frame-`1280` p4 bundle from
  `16:26:11.623` tombstones the initial `0x975b` quest row and emits the
  new `0x98b4/0x60000019d5b1808f` row plus selected ref slot `278`. Replaying
  those exact rows with only the parent p4 sequence rewritten from captured
  `0x0f` to live `0x107` produced local BAP `0x7b` context `60`, frame order
  `144`, payload len `5630`, sha256 prefix `5d336b12d019b904`. Before/after
  screenshots `before-seq107-push.png` and `after-seq107-push.png` show the
  Quest UI changing from `A Titan Rises / Retrieve Your Ship` to
  `Nothing Left but the Fall / Talk to Zavala`; the client remained connected
  through later keepalives until the test was manually stopped.
- The remaining Black Garden notification/progression proof still needs the
  real Black Garden runtime kind/body/selected slot, or an active Black Garden
  capture. The successful frame-`1280` sequence-rewrite result proves the
  transport and resource-sequence requirement for active quests, not the Black
  Garden identity tuple.
- The server-side mutation surface is still useful for live add-quest tests:
  use `-bap-push-mode black-garden-quest-diagnostic` with an orbit-safe trigger
  such as `-bap-push-trigger post-keepalive-45`, but treat this mode as a
  diagnostic row-admission probe. The slot-`283` run rendered a third quest
  card with Jade Rabbit objective text, so it does not satisfy the Black Garden
  add/progression deliverable. Do not repeat the default tuple, explicit
  `meta=1,93,0`, or `tail=0x188b&meta=1,93,0` as-is; all three are now live
  negatives. The next add/progression attempt needs a different runtime
  kind/body or selected-history state, or an active Black Garden capture.
  The broader v2 `D1_V2_RESOURCE_MUTATIONS` fixture/range/list hook existed
  on the exploratory branch that was reverted from `main` for stability, so do
  not treat it as available on this cleaned research branch. The next
  add/progression attempt needs a corrected runtime kind/tail plus
  selected-reference tuple, or an active Black Garden capture, rather than
  repeating the same packet.

### Cutscenes

- LOG anchors for the Moon fly-in are `20260616-161919` at `17:18:54`
  launch / `17:19:25` cutscene and `20260616-172247` at `17:24:37` launch /
  `17:25:10` cutscene / `17:25:23` skip.
- Both Moon launch windows have the same packet shape before the logged
  cutscene: main BAP route/activity select `0x2a/0x2b`, endpoint handoff
  `0x10/0x11`, new activity connection `0x1e/0x1f`, then activity
  selected-account setup and state. In the primary run this starts at
  `17:18:54.022` (`0x2a`) and `17:18:54.957` (`0x1e`); in the comparison run
  it starts at `17:24:38.390` (`0x2a`) and `17:24:39.324` (`0x1e`).
- At the logged cutscene timestamps themselves there is no obvious standalone
  "play cutscene" packet. The primary run at `17:19:25.237` sends only an
  activity selected-account `0x0f` keepalive request. The comparison run around
  `17:25:10` has a small selected-account `0x05` response at `17:25:10.628`
  and a `0x0f` keepalive request at `17:25:10.973`, plus ordinary main BAP
  ping traffic.
- Non-BAP checks did not reveal a trigger. Decrypted Demonware sidecars are
  empty, HTTPS is startup SignOn/content-manifest only, and raw pcap traffic
  outside BAP ports around the cutscene windows is PSN/TCP `:5223` plus one
  DHCP renewal in the primary run.
- The skip point in `20260616-172247` is different: after the logged
  `17:25:23` skip, the activity stream emits selected-account `0x12` responses,
  large `0x0b` rows, and client `0x24`, `0x15`, `0x20`, `0x19`, and `0x1a`
  requests. That looks like post-cutscene transition/state catch-up, not the
  initial trigger.
- Current model: the client starts the Moon fly-in/cutscene from activity
  launch metadata and selected-account/activity state, not from a single
  packet sent at the cutscene timestamp. Packet-only cutscene injection has a
  live negative control; future cutscene probes should replay or mutate the
  launch/state set instead of sending one standalone cutscene-time packet.
- Full timeline recheck strengthens that model: both runs have dense activity
  setup immediately after `0x2a/0x2b`, `0x10/0x11`, and `0x1e/0x1f`, while the
  logged cutscene-start moments only show `0x0f` keepalives plus small
  selected-account `0x05` rows. The `17:25:23` skip in the comparison run
  produces the clear transition burst after the skip, not before it.
- Direct payload extraction makes the launch/state candidate more concrete.
  `tools/analyze_bap_activity_launches.py` parses the subtype-4 `0x2a/0x2b`
  director/activity selection envelope. The two independent Moon launches
  share request selection `f1=0xa4e2dee90d`, `f2=0xf4b3a6a406` in the nested
  field-11 body (`20260616-161919` at `17:18:54.022`,
  `20260616-172247` at `17:24:38.390`). That selection tuple is the clearest
  packet-side Moon destination discriminator found so far.
- The paired subtype-4 `0x2b` state body is launch-relevant but not
  Moon-specific. The Moon launches share `state_sha=465a24eb`, but the
  primary capture's Old Russia/Earth launch at `16:29:17.233` and The Dark
  Within launch at `16:44:02.387` share the same response-state hash with
  different request selection values. Future cutscene probes should target the
  Moon subtype-4 request selection tuple plus subsequent activity
  selected-account state, not the generic subtype-4 response body alone.
- Server audit on the cleaned research branch found no dedicated cutscene
  trigger hook. The available replay experiment is the generic captured
  launch/activity path: `0x2a` subtype-3 handling, `0x10/0x11` activity
  endpoint rewriting via `-bap-replay-activity-endpoint`, peer/world endpoint
  policy via `-bap-replay-peer-udp-endpoint` and
  `-bap-replay-activity-state-udp-endpoint`, and selected-account continuation
  replay on the activity listener.
- The concrete test should use `20260616-172247` as the Moon launch fixture
  because it includes launch, cutscene start, and skip/transition proof. Run it
  as a launch/activity replay fixture with local endpoint rewrites, then verify
  whether launching the same Moon activity from orbit starts the fly-in. The
  negative control is single-frame injection of the cutscene-time `0x0f`/small
  `0x05` traffic; current evidence predicts that will not trigger the fly-in.
- A safer next live cutscene fixture is to keep a compatible main/orbit replay
  baseline and use `20260616-172247` only for the activity capture
  (`--activity-capture .../20260616-172247/... --activity-connection 1`) once a
  deterministic Moon Director launch path or compatible Moon-unlocked main
  replay exists. The earlier all-`20260616-172247` direct fixture remains
  invalid because it disconnected before activity BAP.
- The packet-only negative control is concrete and live-tested:
  `tools/extract_bap_push_hex.py` extracts comparison frame order `459` as
  BAP `0x09` payload
  `0x9:010000f1376a2e08a50000000500000006000000009780`. In the comparison
  activity stream, the following selected-account poll at frame order `461` is
  BAP `0x08` index `39` on connection `1`, so the direct-server probe should
  pair `-bap-push-mode hex`, that `-bap-push-hex` value, and
  `-bap-push-trigger post-id-0x08-39`.
- First live attempt at that direct-server probe used
  `.d1/runlogs/cutscene-packet-only-20260618/` with the Moon-unlocked
  `20260616-172247` capture as both main and activity replay fixture, local
  activity endpoint rewrite, peer UDP disabled, and selected-account token
  rewrite enabled. It is not a valid packet-trigger result: the client
  disconnected with `weasel` on the main BAP connection after the initial
  selected-character snapshot, before character select/orbit and before any
  activity BAP connection opened. The trace boundary is main connection
  `0x00cd -> 0xab -> 0x17 -> 0x02be`, then disconnect; no `post-id-0x08-39`
  trigger fired.
- Valid wrapper-managed negative control
  `.d1/runlogs/cutscene-packet-only-towerbase-20260618/` kept
  `tower-solo-gold` as the replay baseline and injected only the Moon
  cutscene-time `0x09` row into the compatible Tower activity selected-account
  stream. The trigger fired after live selected-account context `41`; the
  server sent one token-rewritten selected-account `0x09` row and summarized
  `push_index=1 push_count=1`. The client did not start a Moon fly-in or
  cutscene; it stayed in ship/loading and later showed `porpoise`. This is a
  valid negative for a standalone packet-triggered cutscene, while leaving the
  launch/activity-state trigger model intact.
- The cleaned research branch now has only a generic disabled-by-default push
  trigger extension for that probe: `post-id-<bap-id>[-N|-from-N]`. This is not
  a cutscene hook and does not reintroduce the reverted exploratory mutation
  surface. The wrapper `tools/ps3_custom_server_capture.py` now exposes
  `--bap-push-hex`, `--bap-push-trigger`, token rewrite, and related push
  controls; supplying `--bap-push-hex` implies server `-bap-push-mode hex`
  unless a different wrapper `--bap-push-mode` is specified.

### Inventory New/Shimmer State

- Sterling package/opening around `17:17:50` creates three new runtime rows via
  generated request token `0x0192`:
  `0x60000019d5b180f4` (`0x954f`), `0x60000019d5a3ede0` (`0x954b`), and
  `0x60000019d5b18807` (`0x954b`). Each response also includes a selected
  `eb4b8439` delta.
- The two created `0x954b` rows decode identically to the existing initial
  `0x954b` row `0x60000019d4579a7f` except for runtime key. All have
  `root.2.1 = 40`, `root.4.0.3 = 8`, and the same visible defaults. That
  rules out a simple new/shimmer bit in the full `0x0eb6ac38` row body for
  this capture.
- The Sterling selected deltas reference the created keys in `eb4b8439` at
  `root.0.3.1[45]` (`0x954f`), `root.0.3.1[58]` (`0x954b`), and
  `root.0.3.1[59]` (`0x954b`). With array-wrapper decoding enabled, the
  earlier `root.0.16.0 = 5/7` candidate disappears; it was caused by reading
  top-level fields before consuming the full 320-slot `root.0.3.1` array.
  In the corrected decode, `root.0.16` is absent for the checked Sterling
  deltas.
- Candidate "seen/equip" requests are generated token `0x0193` item-key
  requests, including the armor/weapon interactions around `17:16:05` through
  `17:16:17`; their responses are selected-character deltas without item-row
  bodies. The 388-byte `eb4b8439` response bodies list current equipment/item
  keys at stable offsets, so these are equip/slot-state updates first and only
  possible seen-state updates second.
- Whole-capture aggregation found 13 `0x0193` requests, and all have the same
  response shape: p0 child `0x30d274d2` with operation-specific length plus p4
  child `0xeb4b8439` body len `388`, with no `0x0eb6ac38` runtime item child.
  This strengthens the negative that `0x0193` is an equip/apply/container
  movement path, not a direct runtime-row seen/shimmer toggle.
- Full selected-delta decode of all 13 `0x0193` response contexts shows the
  same top-level group pattern every time: `root.0.4`, `root.0.9`, and
  `root.0.10` are absent, while `root.0.5` and `root.0.7` are present. The
  created-then-equipped controls use this same pattern, so `0x0193` does not
  expose a special selected-row clear distinct from ordinary movement/apply
  state.
- `tools/analyze_inventory_lifecycle.py --scan-client-key-payloads` now scans
  every client-to-server BAP payload for selected runtime item keys. For all 12
  created rows later targeted by item actions, every client-side key hit is
  exactly the big-endian generated request shape `0x0193 <runtime-key> 00` at
  payload offset `0x2`; no other client packet carries those keys. The focused
  Sterling/control scan also shows the three Sterling-created keys have no
  client-to-server key hits in this capture.
- The three Sterling-created item keys do not have later `0x0193` interactions
  in this capture. Other newly created rows do: examples include
  `0x60000019d5aac2d8` created at `17:15:57.905` then targeted by `0x0193` at
  `17:16:05.619`, and `0x60000019d5b19e20` created at `17:15:53.769` then
  targeted at `17:16:17.014`. Full-token scan shows the last `0x0193` in the
  capture is `17:16:17.014`, before the Sterling openings at `17:17:50`,
  `17:18:07`, and `17:18:14`. The client request shape is confirmed as
  `0193 <u64 runtime item key> 00`; the seen/equip effect is selected-summary
  state, not a runtime item-row update.
- The bounded `17:15:30..17:18:10` generated-request timeline contains four
  `0x0193` item-key requests, plus `0x0388`, `0x0196`, `0x02be`, `0x0321`,
  `0x0195`, and `0x0192` actions. It does not expose a distinct hover-only
  request, so hover-seen behavior remains unproven from this capture.
- Focused selected-reference parsing shows both created-then-equipped examples
  have `root.0.3.1` creation entries with `entry.2 = 1`: key
  `0x60000019d5aac2d8` is slot `44`, kind `0x8145`, metadata `1/98/-`;
  key `0x60000019d5b19e20` is slot `85`, kind `0x8164`, metadata `1/96/-`.
  The later `0x0193` equip responses update only `entry.3`: slot `44` changes
  to `1`, and slot `85` changes to `5`, while adjacent slots receive the old
  `98`/`96` values. This looks like equip-slot/container metadata movement, not
  a proven seen-state clear.
- Later full-snapshot raw metadata weakens `entry.2 = 1` as a standalone
  seen/shimmer-bit candidate. In `20260616-172247` context `2`, the
  created-then-equipped keys still carry `entry.2 = 1` after the earlier
  `0x0193` equip/apply interactions:
  `0x60000019d5aac2d8` appears as kind `0x8145`, metadata `1/1/0`, and
  `0x60000019d5b19e20` appears as kind `0x8164`, metadata `1/5/0`. The three
  Sterling-created item keys also appear with `entry.2 = 1` and high
  `entry.3` values (`103`, `106`, `109`). If equipping marks an item seen,
  the seen bit is not simply `entry.2`; `entry.3` is still best interpreted as
  slot/container metadata.
- Nearby generated tokens after those equips (`0x02be`, `0x0321`) do not touch
  `root.0.3.1`; `0x0321` instead updates `0x0eb6ac38/0x60000019d42416a9`
  under `root.4.3.0 = 1`. No separate server-side item-seen clear packet has
  been isolated in this window.
- The non-generated post-Sterling client traffic also does not expose a
  hover-only seen request. Each `0x0192` Sterling acquisition is followed by
  selected-account `0x08` kind `0x12` incident reports; the relevant 220-byte
  incident bodies include the acquired compact kind at body offset `0xcf`
  (`0x954f` or `0x954b`) but not the acquired runtime item keys. Treat these
  as post-acquisition client reports, not as server-side shimmer/seen state.
- `tools/analyze_inventory_lifecycle.py --scan-client-kind-incidents` now
  makes that selected-account incident pattern reproducible and shows it is
  not Sterling-specific. The created-then-equipped controls also emit
  acquisition-adjacent kind-only incidents before their later `0x0193`
  equip/apply requests: `0x8164` at body offset `0xcc` about 0.206s after
  creation, and `0x8145` at body offset `0xcc` about 0.274s after creation.
  The Sterling rows emit `0x954f`/`0x954b` at body offset `0xcf` about
  0.306..0.409s after creation and still have no runtime-key client hit.
  These incidents are useful acquisition reports, but they do not identify a
  persistent new/shimmer clear.
- The Sterling acquisition deltas are structurally different from the equip
  deltas. Contexts `753..755` create selected-reference entries for slots
  `45`, `58`, and `59` with `entry.2 = 1`, and also include
  `root.0.4`, `root.0.9`, and `root.0.10` acquisition/history-looking groups
  (`root.0.4.0/1` stepping `3/67`, `6/70`, `9/73`; `root.0.10.0` stepping
  `45`, `48`, `51`). Equip deltas such as contexts `737` and `743` omit
  `root.0.4`, `root.0.9`, and `root.0.10`, and move only
  `root.0.3.1[*].entry.3` while carrying `root.0.5`/`root.0.7`. This supports
  treating Sterling as an acquisition/new-item notification bundle, but it
  does not isolate the UI shimmer bit from the rest of that bundle.
- The two repeated pre-Sterling `0x0195` actions at `17:17:37.713` and
  `17:17:38.580` use payload
  `01959495000000000000000096158000000100` and update `b5df2907` plus
  selected-character `eb4b8439`, but create no runtime item row. Existing
  packet notes classify `0x0195` as generic item/container transfer, claim, or
  receive completion. These deltas also carry `root.0.4`, `root.0.9`, and
  `root.0.10`, which weakens those groups as Sterling/shimmer-specific bits;
  they look like broader acquisition/claim/history event state.
- Full decode of the `0x0195` claim contexts `750`/`751` and Sterling
  acquisition contexts `753..755` confirms the inverse group layout from
  `0x0193`: `root.0.4`, `root.0.9`, and `root.0.10` are present, while
  `root.0.5` and `root.0.7` are absent. That makes the
  `root.0.4`/`0.9`/`0.10` bundle an acquisition/claim/history marker, not a
  Sterling-specific shimmer or hover-clear bit.
- The decoded values make that history-marker interpretation sharper.
  `0x0195` contexts `750/751` create no runtime item row but update a
  wraparound-looking `root.0.4.2` ring entry `14 -> 15` with
  `root.0.4.0 = 15 -> 0`, `root.0.4.1 = 63 -> 64`, and
  `root.0.10.0 = 41 -> 42`. The three Sterling acquisitions continue the
  same stream by touching ring entries `0..2`, `3..5`, and `6..8`, with
  `root.0.4.0 = 3/6/9`, `root.0.4.1 = 67/70/73`, and
  `root.0.10.0 = 45/48/51`. Because the same fields advance for non-item
  claim packets, they are not good per-item persistent shimmer bits.
- Runtime-row controls rule out a simple per-item shimmer bit in
  `0x0eb6ac38` for this capture. The two Sterling-created `0x954b` rows
  `0x60000019d5a3ede0` and `0x60000019d5b18807` decode the same as the
  pre-existing initial `0x954b` row `0x60000019d4579a7f` except for runtime
  key: `root.2.1 = 40`, `root.3 = 0x954b`, and `root.4.0.3 = 8` in all
  three.
- Current packet-level claim: this capture shows acquisition/claim event
  bundles and equip/apply movements, but no standalone hover-only seen request
  and no runtime-row new bit. Replaying the acquisition bundle may reproduce
  "new item received" notifications, but persistent shimmer/unseen clearing
  still needs UI proof or a capture with true hover-only behavior.
- Lifecycle aggregation across the whole primary capture found 12 runtime item
  rows that are later targeted by `0x0193 <runtime-key> 00`. For every
  targeted row that is also visible in the later full selected-character
  snapshot, `entry.2` remains `1`; the observed state movement is in
  `entry.3`. Examples: `0x60000019d5aac2d8` changes from creation metadata
  `1/98/-` to later full metadata `1/1/0`, and
  `0x60000019d5b19e20` changes from `1/96/-` to `1/5/0`. Other targeted
  rows follow the same pattern, e.g. `0x60000019d5b191fc` `1/80/- -> 1/96/0`
  and `0x60000019d5b17c05` `1/81/- -> 1/68/0`. This strengthens the negative:
  if `0x0193` marks items seen, the persistent selected-reference bit is not
  `entry.2`.
- The three Sterling-created rows remain untargeted by `0x0193` and unchanged
  in the later full snapshot: `0x60000019d5b180f4` stays `1/103/0`,
  `0x60000019d5a3ede0` stays `1/106/0`, and
  `0x60000019d5b18807` stays `1/109/0`. These are still good candidates for
  reproducing acquisition/new-item notification state, but not for proving a
  hover/equip clear.
- The optional third metadata field is now a concrete live-test candidate
  rather than just an observation. Captured Sterling context `755` has four
  sparse selected-reference entries with slot `59`
  `0x60000019d5b18807` at `meta=1,109,-`; the later full snapshot shows the
  same row as `meta=1,109,0`. The new
  `inventory-acquisition-meta3-diagnostic` mode preserves the other sparse
  entries and sends only that `- -> 0` follow-up after the accepted acquisition
  bundle. Live run
  `.d1/runlogs/inventory-meta3-diagnostic-20260619/` proves this two-packet
  shape is accepted with live p4 sequencing, but the visible loadout UI did not
  change after the push. This weakens the optional-third-metadata hypothesis
  for visible loadout shimmer and keeps the inventory proof open.
- The inventory-tab delayed follow-up
  `.d1/runlogs/inventory-meta3-inventory-tab-delay-20260619/` also keeps the
  proof open. With the inventory tab already visible, the accepted acquisition
  packet changed Materials `4/20 -> 5/20`, then the selected-only
  `meta=1,109,- -> 1,109,0` packet was admitted and the client stayed
  connected through later `0x02be` refreshes. The final screenshots are stable,
  but the acquisition-only control run shows the same fifth-stack presentation
  without a meta3 follow-up, so this does not identify the visible
  new/shimmer/seen field.
- A crop-level visual check of the meta3 inventory-tab screenshots supports the
  same conclusion. Using the repo PNG decoder to compare the Materials tile
  crops from `after-acquisition-before-meta3-clear.png` to
  `after-meta3-clear.png` and `after-meta3-clear-late.png`, the inserted fifth
  tile's mean absolute RGB delta (`25.1` immediate, `24.5` late) is in the
  same range as the existing tiles (`25.5..32.4` immediate, `24.6..31.5`
  late). That makes the visible change row-wide animation/lighting, not a
  fifth-tile-specific shimmer clear caused by the selected-reference follow-up.
- Cross-capture calibration now closes the optional third metadata field as a
  persistent shimmer candidate. Comparing `20260616-161919` creations to the
  next full selected-character snapshot in `20260616-172247` shows the three
  Sterling rows move from sparse `1,103/-`, `1,106/-`, and `1,109/-` to full
  `1,103/0`, `1,106/0`, and `1,109/0` without any key-bearing client request.
  The same sparse-absent-to-full-zero transition also happens for equipped
  controls after `0x0193` and for passive untargeted rows with no item action,
  so `entry.4 = 0` is best treated as full-snapshot/default materialization,
  not a seen/shimmer clear. The Sterling `0x954b`/`0x954f` runtime bodies also
  persist into the later full snapshot unchanged after normalizing embedded
  key, compact kind, and tail selector, leaving no `0x0eb6ac38` runtime-body
  clear field in this evidence.
- `tools/compare_inventory_runtime_snapshots.py` now makes that runtime-body
  negative exact and broader. Comparing primary capture `20260616-161919`
  against later full snapshot `20260616-172247` context `2` finds `28`
  surviving created selected-item rows, including `10` later targeted by
  `0x0193 <runtime-key> 00` and `18` untargeted rows such as the Sterling
  `0x954f/0x954b` creations. All `28` have `body_equal=True` with zero byte
  diffs in their raw `0x0eb6ac38` runtime bodies. The known equip/apply
  controls and passive acquisition rows therefore do not move a persistent
  runtime-body shimmer bit.
- A follow-up live hover probe on the actually newly inserted Materials stack
  is also negative for packet-emitted seen clear. Run
  `.d1/runlogs/inventory-acquisition-hover-new-material-20260619/` shows
  `YELLOW CHROMA` hovering in `inventory-hover-new-material.png`; after that
  hover, generated requests stayed on normal refresh tokens and no plaintext
  request carried `0x60000019d5b18807`. The repeated `0x02be` bodies changed
  only generic bytes (`+0x0429/+0x042a` around acquisition and `+0x0429` after
  hover), with zero hits for the key, kind `0x954b`, or `YELLOW CHROMA`, so any
  UI-local hover state did not surface as an item-keyed BAP action or
  item-identity generated refresh body in this run.
- The concise repro command for the key inventory window is:
  `tools/analyze_inventory_lifecycle.py ... --kind-max 0x95ff --start 17:15:30
  --end 17:18:20 --only-created-with-selected-entry --summary
  --scan-client-key-payloads`. It reduces the window to five item-looking
  rows: two controls (`0x8164` and `0x8145`) that both have exactly one
  big-endian `0x0193 <runtime-key> 00` client hit, and three Sterling rows
  (`0x954f`, `0x954b`, `0x954b`) with no client key hits. The controls change
  later metadata from `1/96/- -> 1/5/0` and `1/98/- -> 1/1/0`; Sterling stays
  `1/103/0`, `1/106/0`, and `1/109/0`. This is the cleanest current falsifier
  for `entry.2` as the persistent shimmer/seen bit.
- The primary run log now bounds what the Sterling window can prove. It logs
  `17:17:50 use "sterling treasure" mystery bag to get item`, then
  `17:18:54 launch to moon`, with no logged hover/equip/inspect step for the
  three Sterling-created items. A tight capture scan over `17:17:50..17:18:54`
  finds only those three `0x0192` creations and compact-kind-only
  selected-account `0x12` reports; no client-to-server packet carries any of
  the new runtime keys and no `0x0193` equip/apply request occurs. Treat the
  primary Sterling window as acquisition-report evidence, not as a captured
  hover/equip seen-clear attempt.
- A live static clear probe generated with `tools/build_selected_ref_push.py`
  sent a sparse selected-reference delta for the known equipped control item
  `0x60000019d5aac2d8`: slot `44`, kind `0x8145`, count `98`, metadata
  `-/1/0` instead of the later full-snapshot `1/1/0`. The valid run
  `.d1/runlogs/inventory-selected-ref-entry2-clear-primary-post10-20260618/`
  fired at main keepalive index `10` and sent one `0x7b` payload, but the
  client answered with BAP `0xab` and showed `porpoise` before a usable
  inventory screenshot. This strengthens the current negative: `entry.2` is
  not a standalone server-side shimmer toggle. A future live proof needs a
  state-coherent acquisition/selected-reference bundle or a capture with a
  true hover-only seen action.
- Selected-summary payload scanning adds one more concrete negative around the
  alleged item-seen path. With
  `tools/analyze_inventory_lifecycle.py --scan-selected-key-payloads`, all
  created items later touched by `0x0193` appear as big-endian runtime keys
  inside 388-byte selected-character summary rows at stable byte offsets
  (`0xd9`, `0xe1`, `0xe9`, `0xf1`, `0xf9`, `0x101`, `0x109`). The key remains
  at the same offset in later summary rows until displaced by later equipment
  changes. In the focused `17:15:30..17:18:20` window, the two
  created-then-equipped controls appear in those summary rows, while the three
  Sterling-created rows have no selected-summary key-table hits. This supports
  interpreting `0x0193` as equip/apply/container state reflected in the
  selected-character summary table, not as a persistent new/shimmer clear.
- Byte-window extraction around those selected-summary key hits shows a
  contiguous key table, not an adjacent per-key flag slot. For example, control
  key `0x60000019d5aac2d8` sits at offset `0xd9` in 388-byte contexts
  `737/739/741/743` beside other `0x60000019...` keys, and the later full
  snapshot context `2` carries the same key table around offsets
  `0x1cf6/0x1d16`. The three Sterling-created keys have no byte-aligned hits
  in that later full selected-child table. This closes the last current
  selected-summary candidate as a persistent per-item shimmer/seen bit.
- Corpus scanning with `tools/find_inventory_seen_candidates.py` extends that
  negative across all durable decrypted BAP captures. The scanner finds 24
  created selected item rows in the `0x8000..0x95ff` item range; 10 later have
  client-to-server key-bearing payloads, and every one is the known
  `0x0193 <runtime-key> 00` equip/apply shape. There are zero repeated or
  non-`0x0193` key-bearing candidates for a hover/inspect seen clear in the
  tracked corpus. This now reproduces directly with a root-level
  `captures/ps3/traffic --suspicious-only` invocation; the exact command is in
  the inventory progress log.
- The same scanner now has `--token-summary` for generated request-token
  counts. The root-level durable corpus summary for the item/reward
  neighborhood is `0x0192=3[len=17:3]`, `0x0193=17[len=11:17]`,
  `0x0194=0`, `0x0195=7[len=19:7]`, `0x0196=6[len=17:6]`, `0x0389=0`,
  and `0x0709=0`. This makes the absence of `0x0194` a direct scanner result
  rather than a one-off static or focused-window observation.
- `tools/find_inventory_seen_candidates.py` now also recurses over arbitrary
  `decrypted_bap.jsonl` layouts and has `--totals-only` for ignored runlog
  sweeps. Re-running the same suspicious/key-bearing scan over 506 local
  `.d1/runlogs` traces finds 10 created selected item rows, zero later
  key-bearing client hits, zero suspicious candidates, and zero generated
  `0x0192/0x0193/0x0194/0x0195/0x0196/0x0389/0x0709` item-family requests.
  This broadens the packet negative to the local live probes as well; it still
  does not identify the persistent visible shimmer field.
- Re-running the focused `17:15:30..17:18:20` window with
  `--scan-client-kind-incidents` confirms the compact-kind-only selected-account
  `0x12` reports are acquisition-adjacent for both classes of rows: the two
  controls report `0x8164/0x8145` about 0.2..0.3s after creation, and the
  Sterling rows report `0x954f/0x954b` about 0.3..0.4s after creation. Since
  only the controls later emit key-bearing `0x0193` requests, these incident
  bodies are report correlation, not a persistent per-item seen clear.
- `tools/find_inventory_seen_candidates.py --scan-kind-payloads` now annotates
  selected-account envelope offsets as well as full BAP payload offsets. The
  focused rerun confirms those compact-kind-only hits are the same incident
  rows as the lifecycle analyzer: pre-Sterling controls use selected-account
  body offset `0xcc`, while the Sterling `0x954f`/`0x954b` reports use body
  offset `0xcf`. This is a tooling clarification, not a new shimmer
  candidate.
- `tools/find_inventory_seen_candidates.py --creation-summary` now groups
  selected item creations by the generated request immediately preceding the
  runtime row. The focused `20260616-161919` summary separates the three
  Sterling `0x0192` creations (`0x954f`/`0x954b`, slots `45/58/59`,
  meta `1,103/1,106/1,109`) from the equip/apply controls: those three rows
  have zero later key-bearing client hits and three compact-kind incident
  reports, while the controls have exactly `0x0193 <runtime-key> 00` hits.
  The latest rerun also includes generated-token totals with `0x0388`:
  primary capture `0x0192=3`, `0x0193=13`, `0x0194=0`, `0x0195=2`,
  `0x0196=6`, `0x0388=10`, `0x0389=0`; durable corpus `0x0192=3`,
  `0x0193=17`, `0x0194=0`, `0x0195=7`, `0x0196=6`, `0x0388=10`,
  `0x0389=0`. This keeps `0x0194` unobserved and leaves the
  new/shimmer field unidentified.
- Static v1.24 token-wrapper scanning shows an adjacent generated item-family
  token `0x0194` between `0x0193` and `0x0195`, but durable decrypted captures
  currently contain zero `0x0194` requests. Treat it as an unmapped static
  neighbor, not as a hover/seen clear, until a capture exercises it.
- A current-boot-ELF pass sharpens that static lead: default RPCS3
  `EBOOT.BIN` (`sha256 81d64ef7...eadee1c`) dispatches item action code `5`
  from `row+0x64` to the observed `0x0193 <runtime-key> 00` wrapper and item
  action code `6` to the adjacent `0x0194` wrapper. The nearby string
  `cui::c_item_progression_reward_item_container` and jump table at
  `0x0133ec40` place this branch in a progression/reward item-container
  component. The `0x0194` wrapper takes the same 64-bit item key and appears
  to serialize `0194 <runtime-key> 00`, but that context weakens it as an
  ordinary hover/seen-clear hypothesis. No durable capture sends `0x0194`,
  and the Sterling window has no later key-bearing clear.
- `tools/analyze_item_action_dispatch.py` now reports wrapper callers outside
  that progression reward-container table. The observed `0x0193` equip/apply
  wrapper has an extra direct caller at `0x007755d4`, while `0x0194` has no
  direct caller outside the action-table case `6` path. This strengthens the
  negative for `0x0194` as an ordinary hover/inspect seen-clear path; keep it
  as an unobserved progression/reward-container action until a capture emits
  it.
- `tools/analyze_item_action_dispatch.py` now also groups generated-request
  wrappers by normalized instruction template. After normalizing branch
  displacements and the token immediate, observed `0x0193` and unobserved
  `0x0194` are the same serializer shape and both stage a u64 argument from
  `r27/r28`; this confirms the static body shape as
  `0x0194 <runtime-key> 00` rather than only "appears to serialize". The
  negative is therefore not the request body shape; it is that `0x0194` still
  has no caller outside the progression/reward item-container table and
  appears zero times in the durable decrypted corpus.
- Expanded current-boot-ELF static checking covers the whole
  `cui::c_item_progression_reward_item_container` action table: cases
  `0..14` map to generated tokens `0x0385`, `0x0387`, `0x0389`, `0x0192`,
  `0x0193`, `0x0194`, `0x0195`, `0x0196`, `0x0388`, and `0x0709`.
  The newly rechecked observed neighbor `0x0196` appears six times in
  `20260616-161919` with 17-byte bodies and compact acknowledgements. Its
  server side only pushes `0xeb4b8439/0x200000000ef35ec8` selected-summary
  rows of length `207` or `224`, with no runtime item row and no selected
  item-key mutation. Its timestamps cluster after quest tracking/reward/accept
  moments, so treat it as reward/progression acknowledgement state, not as a
  persistent per-item new/shimmer clear.
- A live `0x0194` RSP follow-up was invalid. The probe armed only the current
  item-family breakpoints and item action-code `5`/`6` callsites, but RPCS3
  closed the GDB/RSP connection immediately after continue and exited with SPU
  segfaults plus `cond_free` verification failure before the inventory flow or
  any BAP trace. Do not count that run as evidence for or against hover/inspect
  behavior; the static `0x0194` lead remains open, and the next live probe
  should arm later, use a narrower one-shot breakpoint, or capture packet/UI
  behavior without RSP breakpoints.
- A clean no-RSP follow-up avoids the breakpoint instability but still does
  not exercise the static `0x0194` path. Run
  `.d1/runlogs/inventory-no-rsp-hover-open-20260618/` used the marker-free
  main-built server binary, completed
  `tools/input_examples/select_titan_inventory_primary.yml`, and captured the
  primary-slot hover/open checkpoints at flow steps `24` and `27`. The trace
  contains no `0x0193` and no `0x0194`; the only generated request tokens are
  login/selection/refresh tokens (`0x01f7`, `0x00ce`, `0x01f8`, `0x02be`,
  `0x00cd`, and `0x0068`). Treat this as a packet-negative control for
  already-visible primary-slot hover/open, not as a persistent shimmer/seen-bit
  result.
- Static follow-up checked the neighboring current-ELF UI tables around
  `cui::c_investment_item_widget` and
  `c_cui_loot_pickup_item_server_message_component`. Those tables only map to
  local enum/display-state writes and do not load generated request tokens or
  call the common submit helper. The current checker now decodes the exact
  stores: investment item widget cases write byte values `2,0,2,1,0,3` to
  `0(r3)`, loot pickup state writes `0..4` to `1(r31)`, and loot pickup
  display writes `0,1,1,2,2` to `0(r31)`. This rules them out as
  packet-emitting hover/seen-clear paths or persistent item-row fields; the
  remaining static item-family lead is still the unobserved
  progression/reward-container `0x0194` branch.
- Current-ELF string probing does not expose an obvious named item-seen path.
  A focused scan for `seen`/`unseen`/`shimmer`/`new item`/`hover`/`inspect`/
  `viewed` only finds reward/progression/loot/investment component names plus
  unrelated inspection text. Re-running
  `tools/analyze_item_action_dispatch.py` on the current default RPCS3
  `EBOOT.BIN` still verifies the clean hash, maps action code `6` to
  `0x0194`, and reports `token 0x0194: <none>` under callers outside the
  action table. This makes the current static/string path a negative for an
  ordinary hover/inspect seen-clear mechanism, not a solved shimmer bit.
- Follow-up static analysis of `cui::c_investment_item_widget` now has
  reproducible tool output. The render/update path at `0x007d70a8` calls the
  flag helper `0x00470554`, which ORs bits into a local stack byte from
  client-global/UI predicates, and stages a deferred item-id update by storing
  byte `+0x72 = 1` plus halfword `+0x70 = item_id`; the tick path
  `0x007d7358 -> 0x0046ff4c` consumes that item id through a status/cache
  update helper and clears the deferred flag. The same tool now pins the status
  enum source to item/status byte `+0x50d0` and the flag bits to local/global UI
  predicates rather than a selected-reference or runtime-row field. It also
  pins the only direct `+0x50d0` byte store as a local enum-`5` fallback after
  progress/search loops fail. This narrows a likely local presentation/update
  path, but still does not expose a packet-emitted hover clear,
  selected-reference field, or `0x0eb6ac38` runtime-row bit.
- The old `tools/rpcs3_rsp_probe.py` label
  `task18-dispatch-row1c-gate` / "generic row dispatch marks row seen" is not
  an inventory shimmer finding. Disassembly of the v1.24 ELF window
  `0x00d26a50..0x00d26b60` shows a generic task-18 row dispatcher over 45
  stride-`0x18` rows. Callback return `1` sets the task bitmask at `+0x440`;
  callback return `2` sets both `+0x440` and `+0x448`. This is dispatcher
  row-attempt/completion bookkeeping for task row `0x1c`, not a per-item
  selected-reference or `0x0eb6ac38` field.
- The existing loadout script `tools/input_examples/select_titan_inventory_primary.yml`
  is the reusable UI path for shimmer proof. It selects the Titan, opens the
  inventory with Start, moves to the primary weapon slot, captures the hover
  state, presses Cross, and captures the opened item card. It dry-runs cleanly
  through `uv run tools/rpcs3ctl.py flow ... --dry-run`.
- Local inventory acquisition visual controls now add another negative
  boundary. In `.d1/runlogs/inventory-acquisition-hover-new-material-20260619/`
  and `.d1/runlogs/inventory-meta3-inventory-tab-delay-20260619/`, the server
  push visibly adds the fifth Materials stack (`YELLOW CHROMA`) and the tile is
  hoverable, but neither hover nor the sparse `meta=1,109,- -> 1,109,0`
  follow-up produces an isolated shimmer clear. Server generated-request
  summaries for the related local inventory runs show only normal `0x02be`
  refresh/startup tokens and no generated `0x0193`, `0x0194`, or key-bearing
  seen-clear request. This is a local UI/packet negative, not a solved
  new/shimmer field.
- The fixed-cert strong-orbit run
  `.d1/runlogs/inventory-selected-meta0-clear-strongorbit-20260619/` adds a
  second isolated negative. The Materials page stayed at `4/20` before the
  trigger, the first live `0x7b` acquisition push added the fifth
  `YELLOW CHROMA` stack, and the delayed selected-only `meta=-,109,-`
  follow-up was admitted while the page stayed visible. The manual screenshot
  after the follow-up is unchanged from the acquisition-only state, so this
  tuple is not the visible new/shimmer/seen field either.

### Tower NPC State

- The Xander interaction at the logged `17:13:12` time mostly shows
  selected-account activity traffic. The concrete vendor/quest evidence is
  nearby:
  `17:13:04` has selected-account request/response activity and a small
  selected-character refresh, while `17:14:04` is the `0x0388` quest accept.
- The pre-accept vendor sequence is selected-account, not main resource-list:
  client kind `0x15` at `17:13:04.286`, server kind `0x0b` len `1701` at
  `17:13:04.448`, client kind `0x24` at `17:13:04.753`, and later a large
  client kind `0x25` at `17:13:18.750`. This likely opens/queries the Xander
  vendor UI before the main BAP `0x0388` accept mutates quest state.
- The Xander pre-accept `0x15` request body is
  `00000010a803a2c815ff00000000c80200000000000000` with trailer
  `00010450`. Its `a803a2c8` token is not Xander-specific; the same token
  appears in multiple Tower/vendor interactions with different leading words
  and trailers.
- The large pre-accept `0x0b` response is structurally distinct from nearby
  1691-byte vendor/materializer rows: it is 1701 bytes, starts
  `800000c58000000105401d1640aff800`, and ends with
  `030000000040000811c9dc50`. This is the strongest current packet anchor for
  "opened/queried Xander vendor UI", but not yet a decoded "has quest" field.
- The offer response tail `030000000040000811c9dc50` is not Xander-specific.
  The same selected-account kind `0x0b` offer/materializer tail appears on
  other rows in this capture around mission/reward/vendor-like transitions
  (`16:32:16`, `16:38:05`, `16:39:28`, `16:43:09`, `16:46:05`,
  `16:47:50`, `16:52:05`, `16:55:39`, `16:56:11`, and `17:07:44`). Xander's
  row is still the concrete local replay target, but the tail is a generic
  offer/materializer branch marker rather than the NPC identity or
  quest-available bit.
- Cross-capture aggregation within `20260616-161919` shows that the offer-tail
  `0x0b` branch is selected by longer `0x15` request forms. All 11 offer-tail
  materializer rows had a preceding `0x15` selector within 1.2 seconds. Most
  use suffix `a802000000000000`; Xander is the only
  `c802000000000000` variant. Ordinary-tail rows are dominated by 2-byte and
  13-byte selectors. This makes `c802` a target-specific offer selector in a
  generic offer branch, not the original visible marker bit.
- Byte comparison on the same selected-account service token shows the
  ordinary same-family rows before and after accept are nearly identical:
  `17:12:04.656` len `1691` and `17:14:21.757` len `1691` both start with
  `...05401d1640aff800`, end with
  `0c0000000100002047277140`, and have sequence-match ratio `0.988`. The
  Xander quest-offer row at `17:13:04.448` is the outlier: len `1701`, same
  family prefix, a shared central `0x60e`-byte block, but an early
  selector/header difference and terminal tail
  `030000000040000811c9dc50`. That 1701-byte body is the best concrete
  replay/mutation target for vendor-offer UI, even though the prior overhead
  Tower marker remains unresolved.
- `tools/analyze_selected_account_materializers.py` makes the materializer
  diff reproducible. Comparing focus frame `79696` against same-target
  ordinary controls `74812` and `84695` shows the common block starts at
  focus offset `0x61` and control offset `0x80` (`0x60e` bytes, shift `-31`).
  The Xander row also changes early words from ordinary
  `+0x10=0x00000620`, `+0x14=0x4a000000`, `+0x1c=0x60000000` to
  `+0x10=0x00000640`, `+0x14=0x10000000`, `+0x1c=0x00082280`, and replaces
  the ordinary tail with the offer tail. This makes a blind tail-only mutation
  a poor control; the full 1701-byte materializer or a deliberately rebuilt
  header/tail variant is the safer second-layer probe.
- Whole-capture materializer filtering finds 11 selected-account kind `0x0b`
  rows ending in `030000000040000811c9dc50`. Xander frame `79696` is one of
  that generic offer-tail family but has the `05401d16/40aff800` same-target
  family prefix and length `1701`; other offer-tail rows carry different
  target families such as `aa00408e4ee2bfff`, `ac00811c9dc57fff`, or
  `30180000008000c0`.
- The same `a803a2c8` selected-account target appears again after accept at
  `17:14:21.563` on connection `21`, but then the request is the ordinary
  13-byte form `00000010a803a2c815ff000000` with trailer `00c40940`, followed
  by a 1691-byte `0x0b` response at `17:14:21.757` (`sha a5eb3ce0`) that starts
  `800000d20000000105401d1640aff800` and ends with the standard materializer
  tail `000000000c0000000100002047277140`.
- Across the primary capture, the pre-accept Xander request at `17:13:04.286`
  is the only selected-account message containing the suffix
  `0000c802000000000000`. Ordinary `a803a2c8` interactions are 13-byte
  `0x15` requests; the Xander quest-offer interaction is a 23-byte `0x15`
  request with body `00000010a803a2c815ff00000000c80200000000000000` and
  trailer `00010450`. That suffix is the best current affordance/offer selector
  candidate. Because it is client-to-server, it is not itself the original
  visible Tower marker; it is evidence that the client saw an offer state and
  queried/selected the quest-offer variant.
- After the main `0x0388` accept creates selected-character runtime row
  `0x60000019d5b18973` with compact kind `0x972c`, the activity stream sends a
  client selected-account `0x12` incident at `17:14:05.165`. That incident body
  contains the exact suffix `972ca45b014bd30ea6c7b9dcd6` at body offset
  `0xcc`, and that suffix appears only once in the primary capture. Treat this
  as a post-accept report/incident involving the accepted quest row, not as the
  pre-accept NPC quest marker.
- Selected-character pushes before accept do not contain the Xander active
  quest row. Contexts `687` and `691` have no selected-reference entries,
  context `688` carries only a `0x7fff` clear-looking slot `21`, and context
  `690` carries slot `74`, kind `0x8149`, key `0x60000019d5b179f9`,
  metadata `-/91/-`, matching the nearby Rahool decrypt/reward activity. The
  first Xander selected-character reference is still the accept-time context
  `697` slot `282`, kind `0x972c`, key `0x60000019d5b18973`, metadata
  `1/92/-`.
- The later `17:15:35..17:16:35` Zavala/Ikora note has the same post-mutation
  incident pattern: selected-character deltas create/reference compact kinds
  `0x97c2`, `0x9775`, `0x98b9`, and `0x9887`; selected-account `0x12`
  incidents then carry matching compact-kind suffixes such as `0x97c2`,
  `0x9775`, `0x98b9`, and `0x9887`. The `17:16:00.247` main `0x0388`
  response creates selected slot `284`, kind `0x9887`, key
  `0x60000019d5b17f56`, metadata `1/99/-`, and the following
  `17:16:00.781` incident carries the matching `0x9887` suffix. This supports
  the post-mutation report model; it does not identify the earlier Tower
  overhead quest marker bit.
- Current model: the visible Tower "Xander has a quest" affordance is not the
  selected-character active-quest row and not the `0x0388` accept itself. It is
  also not the 1701-byte vendor materializer by itself, because that response
  arrives after the client has already chosen the unique 23-byte offer selector
  and its offer tail is a generic materializer pattern. It is likely carried by
  earlier Tower selected-account/world state.
- Raw pcap review adds an important branch caveat for the Xander capture. The
  `17:12:50..17:14:30` interaction window is peer/world UDP heavy, dominated
  by `192.168.1.195:3074 <-> 73.66.82.134:3074` traffic
  (`2731` outbound and `2617` inbound UDP packets), with additional activity
  UDP to `3.237.246.205:3074`. The selected-account `0x15/c802` selector and
  pre-selector `0x05` rows are still real BAP evidence, but local no-peer
  injections that fail to show the visible Xander affordance should be treated
  as branch/context negatives, not proof that the candidate rows are unrelated.
  The next NPC-state proof needs either a no-peer Xander comparator capture, a
  replay that preserves the peer/world Tower branch, or a direct peerful versus
  no-peer Tower comparison.
- The strongest current offline Xander/NPC offer signature is now exact, but
  still not a live-visible toggle. The long Xander selector
  `0x15/c802` at frame `79687` is immediately preceded by selected-account
  `sensor_auth_update` row frame `79684`/context `222`: kind `0x05`, len `62`,
  SHA `bedcd8fe`, `w08=0x86c0a00b`, `w0c=0xc000000f`,
  descriptor field `body+0x24=0x20000082` -> static index `0x82`
  (`actions` schema, first routine `0x00e3e54c`), and tail
  `029418000347e0`. A root-level durable-corpus scan for kind `0x05`, len
  `62`, and that exact tail finds this row only in
  `captures/ps3/traffic/20260616-161919`. The prior same-class row
  `79542` shares `0x86c0a00b`/index `0x82` but leads to an ordinary `0x0f`
  poll, so the exact late-row deltas and tail matter. Keep this as the
  selected-account offer-state signature; the visible Tower affordance still
  needs a peer-compatible replay or no-peer comparator capture before it can
  be called server-toggle proof.
- A stricter field-combination scan narrows that offline signature to a single
  corpus row. Searching all durable decrypted captures for the final pre-offer
  `sensor_auth_update` spine
  `86c0a00b c000000f 0d081270 000000ff 1986286c 0e009800
  000158d1 20000082 c2100000 20da0575` finds only frame `79684` in
  `20260616-161919`, and that row is followed 25.2 ms later by the unique
  `0x15/c802` Xander selector. The two-row pre-offer state (`79542` then
  `79684`) remains the best offline affordance-state sequence; `+0x08` and
  `+0x24` split pre-offer from the post-accept ordinary row, while
  `+0x28/+0x2c/+0x3c` appear to carry late state/progression/timing fields.
- Focused offer-branch aggregation gives a stronger pre-selector candidate:
  the Xander `0x15` offer selector is preceded by selected-account kind `0x05`
  context `222`, len `62`, sha `bedcd8fe`, body
  `0000001a3eb1986286c0a00bc000000f0d081270000000ff1986286c0e009800000158d120000082c210000020da0575fc810800000000029418000347e0`.
  The shared subtype/word `86c0a00b` appears only six times in server
  selected-account rows in this capture: two large pre-Tower-state snapshots,
  one `17:12:27` sparse row, the two `17:13:02`/`17:13:04` sparse rows
  immediately before Xander, and one unrelated earlier 40-byte row. The exact
  `029418000347e0` tail is unique to context `222`.
- `86c0a00b` is not unique enough to be the marker by itself. The nearby
  62-byte state rows form a tighter pre-selector progression:
  `17:12:59.158` frame `79358` has `w08=0x86c0a008`,
  `w0c=0x4000000f`, tail `029418000344d0`;
  `17:13:02.061` frame `79542` has `w08=0x86c0a00b`,
  `w0c=0xc000000f`, tail `02941800034670`; and `17:13:04.261` frame
  `79684` has `w08=0x86c0a00b`, `w0c=0xc000000f`, tail
  `029418000347e0`. Only the last row is the immediate predecessor to the
  Xander `0x15`/`c802` selector, but the three-row burst is the better live
  probe if the single-row injection is ignored.
- With `tools/analyze_selected_account_state_rows.py --next-client-kind 0x15`,
  the two adjacent `86c0a00b` rows both lead to the same client
  `0x15/c802` Xander selector within a 3-second branch window:
  frame `79542` is 2225.2 ms before the selector and frame `79684` is
  25.2 ms before it. This makes the immediate final row the best row-level
  trigger candidate, and the `79542 -> 79684 -> c802` pair the best
  pre-selector state sequence.
- The closest post-accept equivalent on the restarted selected-account
  connection is frame `84406` at `17:14:17.560`, another 62-byte row with the
  same `1986286c 0e009800 000158d1 ... 94180003` body spine. It has
  `w08=0x86c0a007`, tail `029418000375b0`, and the next same-connection
  `0x15` within 5 seconds is the ordinary 13-byte same-target selector
  `000010a803a2c815ff000000`, not `c802`. No post-accept row in
  `17:14:15..17:14:23` contains `86c0a00b`. This is the strongest in-capture
  before/after boundary for the Xander offer affordance, but still not a
  visible server-side toggle proof.
- `tools/analyze_selected_account_state_rows.py --frame-order` now makes the
  exact boundary reproducible in one diff. Comparing pre-offer frames
  `79542` and `79684` against post-accept frame `84406` shows the shared
  62-byte spine and exact mutable fields: `+0x08` is `0x86c0a00b` on both
  pre-offer rows and `0x86c0a007` post-accept; `+0x24` changes from
  `0x20000082` to `0x2000008a`; `+0x28` changes across
  `0x82100000 -> 0xc2100000 -> 0x02100000`; `+0x2c` changes from
  `0x20ca0575/0x20da0575` to `0x22aa0575`; and the final halfword advances
  from `0x4670/0x47e0` to `0x75b0`. The immediate pre-offer row `79684`
  still has the strongest timing relation: the unique `0x15/c802` selector
  follows 25.2 ms later.
- The same analyzer now has `--diff-by-byte`, which initially narrowed a clean
  in-capture state candidate to byte `+0x0b`: pre-offer rows `79542` and
  `79684` have `body[0x0b] = 0x0b`, while post-accept ordinary-branch row
  `84406` has `body[0x0b] = 0x07` (`xor mask 0x0c`). The adjacent
  non-rolling candidate region remains `+0x24..0x2d`
  (`0x20000082/0x82100000/0x20ca0575` or
  `0x20000082/0xc2100000/0x20da0575` before accept versus
  `0x2000008a/0x02100000/0x22aa0575` after accept). Treat this as a field
  candidate set, not as a proven single-bit overhead marker.
- Static current-ELF disassembly narrows the first-layer kind-`0x05` handler
  further. The handler at `0x0027625c..0x00276398` matches byte-for-byte
  between `.d1/ps3-capture/EBOOT.1.24.elf`, the default RPCS3
  `EBOOT.BIN`, and `EBOOT.1.24.signon8443.signedmanifest.elf`; it reads the
  decoded row at `body+0x24` (`lwz r4,0x24(r30)`), rejects `-1`, writes that
  value into a small stack tuple, and uses its low 13 bits as the lookup index
  for a global descriptor path. For the Xander boundary, the pre-offer value
  `0x20000082` and post-accept value `0x2000008a` share the same table group
  but differ in low index `0x82` versus `0x8a`. This makes `body+0x24` the
  strongest static field target; `+0x28/+0x2c` remain correlated capture
  deltas, not fields proven consumed by this handler.
- `tools/analyze_selected_account_state_rows.py --decode-kind05-lookup` now
  makes that split reproducible. Across all len-62 kind-`0x05` rows in the
  primary capture, `raw=0x20000082/group=0/index=0x82` appears only on the
  three pre-Xander rows (`79358`, `79542`, `79684`), while
  `raw=0x2000008a/group=0/index=0x8a` appears only on post-accept frame
  `84406`. Of the three `index=0x82` rows, the final two are followed by the
  unique long `0x15/c802` Xander selector; the first is an earlier progression
  row with no same-window `0x15` selector. This made `body+0x24` the first
  live mutation target; the live one-word test below is now a negative as
  delivered/paced, so `+0x28/+0x2c`, timing, or a larger state window remain
  possible requirements.
- With `--elf` pointed at the current RPCS3 1.24 `EBOOT.BIN`, the same
  analyzer now resolves the pointer-table entry used by that lookup. The base
  at `0x01898168` starts with the selected-account kind-name string pointers
  through `index=0x30`, then adjacent helper/descriptor vectors begin at
  `index=0x34`. The pre-offer `index=0x82` rows resolve through table slot
  `0x01898370 -> 0x01850ee0`, whose first descriptor pair is
  `0x00e3e54c/0x01891798`; the post-accept ordinary row's `index=0x8a`
  resolves through `0x01898390 -> 0x01850f20`, first descriptor pair
  `0x00e3ce00/0x01891798`. A recursive `--traffic-root captures/ps3/traffic
  --body-len 62 --contains 20000082` check still finds that descriptor only
  in the three pre-Xander rows from `20260616-161919`.
- `tools/analyze_selected_account_state_rows.py --dump-kind05-static-range`
  now prints that current-ELF pointer-table region without needing a capture
  input. A control range `0x00:0x38` reproduces the documented kind-name
  strings through `refresh_inspirations`, then shows the helper-vector region;
  the Xander range shows `index=0x82 -> 0x01850ee0` sits among adjacent
  descriptor vectors, while `index=0x8a -> 0x01850f20` points at a
  byte-comparator vector. Ghidra decompilation of the first descriptor
  functions confirms `0x00e3e54c` and `0x00e3e62c` are thunks to an
  empty-return helper, while `0x00e3ce00`, `0x00e3ce1c`, and `0x00e3ce40`
  are byte/char/short comparator helpers.
  A later analyzer update resolves the shared second descriptor pointer:
  both `index=0x82` and post-accept `index=0x8a` carry
  `schema0=kind=0x16140000:offset=0x3c:name=actions`. The Xander split is
  therefore the descriptor routine selected for the same `actions` schema
  field, not a different schema-field name.
  Current interpretation: `body+0x24` selects a descriptor/comparator vector,
  not a direct "NPC has quest" bit. This strengthens the Xander offer-path
  discriminator but keeps the visible NPC affordance/toggle deliverables open;
  the next proof needs selected-account state-machine semantics or captured
  timing, not another isolated `+0x24` flip.
- The Xander pre-selector row class is now tied to the client's own
  selected-account kind name. With `--elf`, the analyzer resolves kind `0x05`
  to `sensor_auth_update`; the immediate `17:12:56.9..17:13:05` Xander branch
  window contains zero `sensor_sense_update` (`0x06`) rows and zero
  `sensor_message` (`0x07`) rows. Static disassembly shows `0x002767e0` is the
  simple kind-name lookup over `0x01898168`, while the broader
  `0x0027673c -> 0x00278b90` path feeds the `body+0x24` descriptor key through
  a generic schema/descriptor walker. Treat the current Xander signature as a
  `sensor_auth_update` descriptor-state transition, not a decoded one-bit NPC
  marker.
- The server-to-client selected-account payloads do not contain the Xander
  client offer-selector bytes `0000c802000000000000`, and only one
  server-to-client row contains the generic `a803a2c8` target bytes. This
  means `c802` is client-derived from local selected-account/world state, not
  echoed from a server row verbatim.
- The control target now has two layers: replay/mutate the `86c0a00b` kind
  `0x05` state row before interaction to see whether the client chooses the
  23-byte `0x15`/`c802` offer selector and shows the overhead affordance, then
  replay or mutate the matching 1701-byte offer-tail `0x0b` materializer to
  prove the vendor offer UI path.
- The first-layer Xander probe is concrete but still not live-proven. Frame
  order `79684` extracts as selected-account BAP `0x09` kind `0x05` len `62`,
  payload
  `0x9:010000f1376a2e088e000000050000003e0000001a3eb1986286c0a00bc000000f0d081270000000ff1986286c0e009800000158d120000082c210000020da0575fc810800000000029418000347e0`.
  On capture connection `20`, the preceding `0x0f` poll at frame `79679` is
  BAP `0x08` index `87`, and the following unique Xander `0x15`/`c802`
  selector at frame `79687` is index `88`.
- Live RPCS3 run `.d1/runlogs/xander-state-probe-20260618-020319/` showed
  that the capture-side trigger `post-id-0x08-87` does not fire on the current
  `tower-solo-gold` replay path: the activity connection reached only 59
  BAP `0x08` requests before reset/disconnect, and the injected row was never
  sent. In that live path the analogous kind `0x25` request was BAP `0x08`
  line `52`, outer context `54`, frame order `302`, so the next probe should
  use `post-id-0x08-52` with `--bap-push-rewrite-selected-account-token`
  instead of manually editing the captured selected-account service token.
- `tools/analyze_selected_account_state_rows.py` now captures this state-row
  comparison directly. Use it with `--body-len 62 --show-words
  --diff-by-offset` for the focused Xander window, or with `--contains
  86c0a00b` to enumerate all same-word selected-account rows across the
  capture.
- `tools/analyze_xander_offer_state_delta.py` now reproduces the Xander
  first-layer state target in one command. It finds the unique
  `0x15/c802` selector, its immediate predecessor `0x09` kind-`0x05`
  frame `79684` (`sha bedcd8fe`), the closest same-class non-immediate
  control frame `79542` (`sha 5bca814b`), and the following offer-tail
  materializer frame `79696`. The same-class pre-offer delta is limited to
  word offsets `+0x04`, `+0x10`, `+0x14`, `+0x28`, `+0x2c`, and the final
  halfword, so later live mutation should target those fields or the broader
  `+0x24..0x2d` status/flag region rather than replaying unrelated Xander
  suffix windows.
- Follow-up run
  `.d1/runlogs/xander-state-probe-live-token-20260618-021302/` attempted that
  token-rewritten `post-id-0x08-52` probe but never reached orbit/activity:
  the game rendered character select and kept main BAP keepalives flowing, yet
  remote-pad and keyboard Cross input did not select the Titan. The corrected
  trigger was therefore not exercised.
- Corrected run
  `.d1/runlogs/xander-state-probe-post52-20260618-032957/` did reach the
  activity selected-account connection. The deterministic
  `tools/input_examples/from_charselect_titan_tower_launch_panel.yml` flow
  resolved the character-select input flake and the main connection emitted
  selected-character `0x02be` at context `58`. In this strict local command,
  however, the activity selected-account branch sent only 11 client `0x08`
  requests before disconnecting at the request whose selected-account kind is
  `0x0e`; the `post-id-0x08-52` trigger did not fire, server summary reports
  `push_count=0`, and the final screen shows `porpoise`.
- Trace checks for the corrected run found no
  `0000c802000000000000` selector and no frame-`79684` tail
  `029418000347e0`, because the candidate state row was never sent. This
  confirms the remaining blocker is replay-branch compatibility, not the input
  script or token-rewrite mechanism. The next live proof should either rerun
  with the older activity selected-account continuation profile that reaches
  request 52+, or intentionally lower the trigger for a row-admission-only
  probe while treating that as non-analogous to the captured Xander timing. The
  second-layer materializer remains frame order `79696`, the selected-account
  `0x0b` len `1701` offer-tail row, to test after the first-layer state row is
  injected successfully.
- Compatibility rerun
  `.d1/runlogs/xander-state-probe-compat-20260618-continue1/` is invalid as a
  protocol result because it used the character-select-only Tower launch flow
  from the title screen and never reached activity.
- Valid title-aware compatibility rerun
  `.d1/runlogs/xander-state-probe-compat-titleflow-20260618/` used
  `tools/input_examples/select_titan_tower_launch_panel.yml` and the older
  selected-account continuation flags. It selected the Titan, reached Tower
  activity, and improved the strict-profile run from 11 to 35 selected-account
  `0x08` requests. It still reset after outer context `37`, selected-account
  kind `0x15`, declared len `3`, body `000000`, before the
  `post-id-0x08-52` trigger. The server reports `push_count=0`; trace checks
  find no `c802` selector and no frame-`79684` tail. This is not a negative
  proof for the frame-`79684` row, only a replay-profile boundary.
- Release-24 and release-24-plus-nonstatus-15 runs improved the boundary model
  but still did not send the frame-`79684` push:
  `.d1/runlogs/xander-state-probe-release24-20260618/` and
  `.d1/runlogs/xander-state-probe-release24-ns15-20260618/` each reached 45
  activity selected-account `0x08` requests, released the preserved responding
  `0x24` branch after ten deferred polls, then hit a selected-account kind
  `0x2f` request followed by a short kind `0x15`, declared len `3`, body
  `000000`, trailer `00ee0000`. Neither run reached `post-id-0x08-52`; server
  summaries have `push_count=0`, and trace checks find no
  `0000c802000000000000` selector and no `029418000347e0` candidate-row tail.
- Offline capture review of the corresponding `tower-solo-gold` tail showed
  that the captured terminal-looking selected-account branch is not byte-shape
  identical to live. The captured branch at event `146` is kind `0x15`,
  declared len `2`, body `0000`, trailer `0000a140`, followed by server rows
  `0x05`, `0x0b`, `0x01`, and `0x02`; live sends declared len `3`, body
  `000000`. Because other captured status branches also use len `2`/body
  `0000`, this compatibility is only valid after the captured branch is already
  classified as a terminal burst, not as a generic short-`0x15` equivalence.
- Replay compatibility now accounts for this boundary in `internal/bap/replay.go`:
  selected-account kind `0x2f` is skippable in terminal-short release paths,
  and small all-zero short-`0x15` bodies of len `1..3` are compatible only on
  terminal-burst branches. `internal/bap/replay_test.go` adds
  `TestCaptureReplaySelectedAccountShort15ReleaseSkipsNoResponse2FBeforeTerminalBranch`.
  `go test ./internal/bap` passes with this gate.
- The corrected terminal2 live run
  `.d1/runlogs/xander-state-probe-release24-ns15-terminal2-20260618/` did not
  exercise the new `0x2f`/terminal-small-zero path because the live stream sent
  an immediate short `0x15` right after the responding-`0x24` release, and the
  server still answered the minimal `0x05`/len-`6` response. It reached 35
  selected-account `0x08` requests, reported `push_count=0`, and ended at
  `porpoise`.
- Replay support for the immediate short `0x15` after releasing the responding
  `0x24` branch is implemented in `internal/bap/replay.go` and covered by
  `TestCaptureReplaySelectedAccountPost24ReleaseShort15UsesCapturedContinuation`.
  `go test ./internal/bap` passes. The first live rerun
  `.d1/runlogs/xander-state-probe-post24-short15-20260618/` is invalid as a
  protocol datapoint: SignOn and content manifest requests succeeded, but the
  client stopped at `marionberry` before opening any BAP connection, so the new
  selected-account path was never exercised.
- Wrapper-managed RPCS3 runs found the `marionberry` cause: d1-server STUN/NAT
  listeners were bound to `127.0.0.1`, while RPCS3 redirected Demonware STUN
  traffic to `127.0.0.2`. `tools/ps3_custom_server_capture.py` now has
  `--stun-listen-ip` so local RPCS3 runs can keep DNS/HTTP/BAP on
  `127.0.0.1` and bind STUN to `127.0.0.2` without raw `--server-arg=-stun`
  overrides.
- Corrected wrapper runs prove the three-row Xander pre-selector burst is
  packet-admitted when fired early enough. `post-id-0x08-52` still did not fire
  before teardown, and `post-id-0x08-43` built the plan after the terminal
  boundary and hit a broken pipe. `post-id-0x08-40` fired at selected-account
  context `42` in
  `.d1/runlogs/xander-state-probe-wrapper-stun2-post24-short15-push40-20260618/`;
  the server sent all three token-rewritten selected-account `0x09` rows
  (`029418000344d0`, `02941800034670`, `029418000347e0`) and summarized
  `push_index=3 push_count=3`.
- The materializer probe
  `.d1/runlogs/xander-state-materializer-pertrigger-20260618/` paired the
  admitted three-row pre-selector burst with frame `79696`, the selected-account
  `0x0b` offer materializer (`len=1718` BAP payload, `0x0b` body length
  `1701`, tail `030000000040000811c9dc50`). Fired at
  `post-id-0x08-from-40`, the server built a four-packet plan and sent all four
  token-rewritten pushes; summary reports `push_index=4 push_count=4`.
- That materializer timing/shape is still not a server-control proof for the
  visible Xander affordance. The visible state remained in ship/loading
  (`current-after-wait.png`), the selected-account stream disconnected after the
  push burst, and the subsequent character/login stream emitted `0xab`
  application-wrapper payloads before disconnect. This makes the one-off
  early-selected-account materializer injection a negative result for visible
  proof, not a proof that Xander's marker is unrelated to selected-account
  world state.
- A focused larger-window probe is now also negative for visible proof at the
  early replay timing. `tools/extract_bap_push_hex.py --start 17:12:58.6
  --end 17:13:04.3 --conn-index 20 --id 0x09 --selected-account-kind 0x05
  --join` extracts 16 ordered selected-account kind-`0x05` rows before the
  Xander selector, including the prior three-row tails `029418000344d0`,
  `02941800034670`, and `029418000347e0`. Live run
  `.d1/runlogs/xander-state-window16-pertrigger-20260618/` sent all 16
  token-rewritten rows (`push_index=16 push_count=16`), but the activity stream
  continued repeated kind-`0x0f` polling and ended with only the short kind
  `0x15` body `000000`, trailer `00ee0000`. It did not emit the unique
  `0000c802000000000000` selector, and screenshots stayed in orbit/ship/loading.
  This is no longer the full captured lookback: the strict 8-second lookback is
  17 rows from `17:12:56.9..17:13:04.3`, and the broader conn-20 pre-Xander
  response slice is 84 selected-account `0x09` rows from
  `17:12:23.6..17:13:04.3`.
- The strict 17-row lookback has also been live-tested. Run
  `.d1/runlogs/xander-state-window17-pertrigger-20260618/` used
  `post-id-0x08-from-40`, `per-trigger`, selected-account token rewriting, and
  the same title-to-Tower-launch input flow. It sent all 17 selected-account
  `0x09`/kind-`0x05` rows from `17:12:56.9..17:13:04.3`, including frame
  `79226`/ctx `206`; the activity session summary reports
  `push_index=17 push_count=17`.
- The 17-row run did not make the client choose the Xander branch. A targeted
  selected-account request search found no `0000c802000000000000` selector;
  after the injected rows the client continued kind `0x0f` polling through
  context `68`, sent only the terminal short kind `0x15`, body `000000`,
  trailer `00ee0000`, and later showed `porpoise`. The flow checkpoint stayed
  in ship/loading, so this is a negative for visible-affordance proof at early
  replay timing, not a negative for selected-account world state generally.
- Current status: the Xander candidate row set and materializer are
  packet-admitted, but the visible quest-marker state remains unproven. The
  strict 17-row and broader 61-row kind-`0x05` lookbacks are now both live
  early-timing negatives. The first full 84-row conn-20 attempt was only a
  partial admission test: the 20ms burst sent 30 of 84 rows, then the client
  reset on packet 31. The 150ms paced follow-ups did not complete the set
  either: `from-40` stalled before injection, and `from-27` sent 17 of 84 rows
  before the client reset while packet 18 was being written. The corrected
  `chunk:5` all-84 follow-up crossed that boundary and logged 22 pushed rows,
  but failed on the next write with `broken pipe`. Exact ordinal extraction
  shows rows `#021` and `#022` were written and row `#023` is the first
  unsent boundary row. The next useful probe is row `#023` or `#023..#025`
  isolation, or a captured-timing replay path that reaches the real
  `post-id-0x08-52+` selector region.
- Comparator audit: durable capture `LOG` files only mention Xander in
  `captures/ps3/traffic/20260616-161919/LOG`, and a root
  `analyze_xander_offer_state_delta.py --traffic-root captures/ps3/traffic`
  scan finds the `000000c80200000000000000` selector only in that capture.
  The broader offer-tail corpus still has other vendor/offer branches, but
  none share Xander's `c802` selector, `0x05401d16/0x40aff800` materializer
  family, and immediate `0x05`/len-62 `0x20000082` predecessor. There is
  therefore no existing no-peer Xander comparator to close the visible-toggle
  deliverable offline; the remaining proof must come from a new comparator
  capture, a peer/world-compatible replay, or isolating the first unsent
  84-row lookback boundary row.
- `tools/analyze_xander_offer_state_delta.py --only-focuses` now keeps that
  root corpus proof concise by suppressing zero-match captures. Re-running it
  over `captures/ps3/traffic` still emits exactly one focus: the
  `20260616-161919` `17:13:04.286` client `0x15/c802` selector, immediate
  `17:13:04.261` kind-`0x05` predecessor (`sha=bedcd8fe`), prior same-class
  control `17:13:02.061` (`sha=5bca814b`), and following 1701-byte
  materializer (`sha=8519d66a`). The same-class branch split remains
  `79542 -> 0x0f poll` versus `79684 -> 0x15/c802`, so this is still an
  exact offer-path signature, not a visible Tower marker/toggle proof.
- The server now supports `-bap-push-cadence chunk:<n>` for that split replay:
  each matching trigger sends up to `n` remaining pushes. This provides a
  middle path between the failed all-at-once burst and the too-slow one-row
  `per-trigger` cadence. The first valid `chunk:5` trial fired and advanced
  farther than the old 17-row boundary, so repeat runs should narrow the
  boundary instead of repeating the same full all-84 shape.
- `tools/extract_bap_push_hex.py --summary` now prints row ordinals for these
  selected-account windows. The valid suffix-15 run admitted old all-84 rows
  `#15..#34`; therefore the next defined suffix isolation target is rows
  `#35..#57`, extracted with `--start 17:12:27.0 --end 17:12:45.7`
  plus `--conn-index 20 --id 0x09`. That window is 23 small kind-`0x05` rows
  (`1537` payload bytes) and avoids the giant setup/materializer rows already
  admitted in the prior suffix control.
- Live Xander chunked all-84 follow-up
  `.d1/runlogs/xander-state-window84-chunk5-twostep-20260618/` fixed two
  invalid setup attempts and proved `chunk:5` fires on the real activity
  selected-account stream. The server built the full 84-row plan at
  `post-id-0x08-from-27` and logged 22 token-rewritten selected-account
  `0x09` pushes before the next write failed with `broken pipe`; the session
  summary shows `push_index=20`, `push_count=84` because the failing five-row
  chunk was not committed complete. No `0000c802000000000000` Xander selector
  was observed. This crosses the old 17-row boundary but does not complete the
  all-84 replay. Deterministic match-index extraction now shows rows `#021`
  and `#022` were logged as sent, while row `#023` is the first unsent
  boundary row; isolate `#023` or `#023..#025` next.
- Live row-`#023` solo probe
  `.d1/runlogs/xander-state-window84-row23-solo-20260618/` reached the Tower
  activity selected-account connection and sent exactly one token-rewritten
  `0x09` push at `post-id-0x08-from-27`. The pushed row was kind `0x02`, body
  len `5`, tail `a164000000`; the server logged
  `push_index=1 push_count=1` and no write-side broken pipe for the solo row.
  The activity connection continued through later selected-account polls, then
  reset and the client showed `porpoise`. This means row `#023` is admissible
  by itself, but not sufficient for a stable Tower/Xander state. Next isolate
  rows `#023..#025` together to test whether the following kind `0x05` and
  kind `0x1d` rows complete the mini-state transition.
- Live rows-`#023..#025` follow-up
  `.d1/runlogs/xander-state-window84-row23-25-20260618/` sent the next
  mini-bundle cleanly at `post-id-0x08-from-27`. The session summary records
  `push_index=3 push_count=3`, with token-rewritten payload lens `22`, `76`,
  and `21`. The client did not choose the unique Xander
  `0000c802000000000000` offer selector; it continued through ordinary
  kind-`0x0f` polls, hit the short terminal kind-`0x15` request, reset, and
  displayed `porpoise`. Rows `#023..#025` are therefore admitted together but
  still not sufficient for visible Xander state. Do not repeat this boundary
  bundle unchanged; move to later suffix windows or solve captured request
  timing.
- Live suffix follow-ups
  `.d1/runlogs/xander-state-window84-suffix35-57-pertrigger-20260618/` and
  `.d1/runlogs/xander-state-window84-suffix58-84-pertrigger-20260618/` admitted
  the remaining practical all-84 suffix bands at `post-id-0x08-from-27`. The
  `#035..#057` run sent all 23 kind-`0x05` rows (`push_index=23`,
  `push_count=23`); the `#058..#084` run sent all 27 selected-account rows
  (`push_index=27`, `push_count=27`), including strict lookback rows
  `#068..#084` and final frame `79684` tail `029418000347e0`. Neither run made
  the client emit the unique Xander `0000c802000000000000` selector; both ended
  in the normal short kind-`0x15`/`00ee0000` terminal path and `porpoise`.
  Further Xander work should switch to captured-timing replay compatibility or
  state decoding rather than repeating suffix replay.
- Added `tools/mutate_selected_account_push.py` for field-level NPC/Tower
  probes. It can copy selected-account body fields from one captured row into
  another and emit a `-bap-push-hex` entry without hand-editing payload hex.
  The first concrete Xander candidate starts from the post-accept same-spine
  row frame `84406` and copies pre-offer frame `79684` words `+0x08`,
  `+0x24`, `+0x28`, and `+0x2c`. That changes exactly the status-looking
  bytes `+0x0b`, `+0x27`, `+0x28`, `+0x2c`, and `+0x2d` while preserving the
  post-accept row envelope and rolling tail. The valid live rerun below makes
  that broader candidate a negative as delivered/paced.
- After current-ELF handler narrowing, the next concrete Xander candidate is
  now a one-word mutation: base frame `84406`, source frame `79684`,
  `--copy-word 0x24`. It changes only byte `body+0x27`
  (`0x8a -> 0x82`), making the post-accept row decode to
  `raw=0x20000082/group=0/index=0x82` while preserving the post-accept row's
  envelope, tail, `w08=0x86c0a007`, and correlated `+0x28/+0x2c` words. This
  became the minimal live toggle candidate; the later
  `.d1/runlogs/xander-state-mutated-postaccept-index24-20260618/` run tested
  it directly.
- Live no-RSP attempt
  `.d1/runlogs/xander-state-mutated-postaccept-fields-20260618/` did not
  test that candidate. The corrected wrapper used a separate research binary
  (`.d1/bin/d1-server-research-xander`) because the clean main-built
  `.d1/bin/d1-server-current` lacks
  `-bap-push-rewrite-selected-account-token`, but the deterministic launch
  flows never left orbit: screenshots after the nominal launch still showed
  `SET DESTINATION`. The BAP session summary had `pushes_sent=""`,
  `push_index=0`, and `push_count=0`, with no activity selected-account
  connection. Treat this only as an invalid setup/run-control note.
- Valid rerun
  `.d1/runlogs/xander-state-mutated-postaccept-fields-rerun-20260618/`
  corrected the setup far enough to exercise the candidate on the real Tower
  activity selected-account stream. `charselect_titan_orbit.yml` selected the
  Titan and reached orbit (`similarity=0.924259` against the orbit prompt);
  the old cursor-based orbit-to-Tower step then stalled, but manual calibrated
  pad input opened the Director, selected Tower, and pressed the Launch button.
  The activity selected-account connection opened on `127.0.0.1:65516`, and
  the server sent exactly one mutated kind-`0x05` row at
  `post-id-0x08-from-27`: `pushes_sent="#1:bap=0x9(selected-account)/len=79"`,
  `push_index=1`, `push_count=1`. The selected-account token was rewritten
  from captured `0000f1376a2e088e` to live `0000f1376a2dc728`
  (`payload_head=010000f1376a2dc728...`). The client continued through kind
  `0x25`, repeated deferred kind-`0x0f` polls, then the terminal short
  kind-`0x15` path and showed `porpoise`; no unique Xander
  `0000c802000000000000` selector or visible Tower/Xander proof was observed.
  This is a valid negative for the minimal mutated post-accept row candidate as
  delivered and paced here, not a negative for all Xander selected-account
  world-state candidates.
- Live no-RSP one-word lookup test
  `.d1/runlogs/xander-state-mutated-postaccept-index24-20260618/` exercised
  the `--copy-word 0x24` candidate itself. `select_titan_orbit.yml` reached
  orbit; `orbit_launch_tower.yml` failed at step 7 because the cursor missed
  `SET DESTINATION`, so manual pad calibration opened the Director, selected
  Tower, and launched. The activity selected-account connection opened on
  `127.0.0.1:50317`, the live token was `0000f1376a2dc728`, and the session
  summary recorded exactly one 79-byte selected-account push:
  `pushes_sent="#1:bap=0x9(selected-account)/len=79"`. The client produced
  repeated kind-`0x0f` polls, then the ordinary short kind-`0x15`/`00ee0000`
  terminal path; a targeted log search found no
  `plaintext_hex=.*0000c802000000000000`, and the final screenshot showed
  `porpoise`. This is a valid negative for the one-word `body+0x24`
  lookup-index flip as delivered/paced here. It does not disprove correlated
  fields `+0x28/+0x2c`, a materializer row, captured timing, or larger
  state-window requirements.
- The expanded post-accept Xander mutation from frame `84406` using pre-offer
  frame `79684` words `+0x08`, `+0x10`, `+0x14`, `+0x24`, `+0x28`, and
  `+0x2c` is now a valid live negative as delivered/paced. Run
  `.d1/runlogs/xander-state-mutated-expanded-fields-fresh-20260618-182632/`
  opened the activity selected-account stream, rewrote the live token to
  `0000f1376a2dc728`, and sent one 79-byte selected-account push
  (`pushes_sent="#1:bap=0x9(selected-account)/len=79"`). The client continued
  through ordinary kind-`0x0f` polls and the short terminal kind-`0x15`
  `000000`/`00ee0000` path, never emitted the unique
  `0000c802000000000000` Xander selector, and ended at `porpoise`. This
  exhausts the current post-accept-row field-mutation family; further Xander
  work should focus on captured-timing replay compatibility, materializer
  sequencing, or decoding selected-account world-state semantics.
- A same-shape in-capture recheck narrows the pre-selector row fields without
  changing the live conclusion. Only two primary-capture rows share the exact
  Xander pre-selector shape (`len=62`, `w08=0x86c0a00b`,
  `w0c=0xc000000f`, `body+0x24=0x20000082`): frame `79542`, which leads
  24.5 ms later to an ordinary `0x0f` poll, and frame `79684`, which leads
  25.2 ms later to the unique `0x15/c802` selector. Their non-counter word
  deltas are `+0x10: 0x0d082270 -> 0x0d081270`,
  `+0x14: 0x000000fb -> 0x000000ff`,
  `+0x28: 0x82100000 -> 0xc2100000`, and
  `+0x2c: 0x20ca0575 -> 0x20da0575`; `+0x04` and tail `+0x3c` still look
  rolling/order-like. Those candidate fields overlap the already-negative
  expanded live mutation, so this strengthens the row/field candidate while
  confirming that the current late post-accept mutation route is not a visible
  NPC-affordance proof.
- Static kind-`0x05` follow-up reclassifies `body+0x24` as a
  descriptor/comparator index rather than a direct NPC marker bit. The
  pre-Xander value `0x20000082` selects table index `0x82`, first entry
  `0x00e3e54c`, a custom descriptor routine that embeds immediate `0x1f4`.
  The post-accept value `0x2000008a` selects index `0x8a`, first entry
  `0x00e3ce00`, in the simple byte-comparator routine family. This explains
  why the live `0x8a -> 0x82` one-word mutation was accepted but did not make
  the client emit the `0x15/c802` Xander offer selector: it swaps descriptor
  class without reconstructing the selected-account state-machine inputs.
- A filtered Tower offer-branch pass makes the Xander branch uniqueness
  reproducible without the broad 359-row selected-account `0x15` table. In
  the focused `17:10:00..17:18:45` Tower window, exactly one selected-account
  branch has an `offer-tail` materializer: the Xander selector at
  `17:13:04.286`, request body suffix `000000c80200000000000000`, previous
  state frame `79684`/sha `bedcd8fe`, and materializer frame `79696`/sha
  `8519d66a`. The later logged `17:16:something` Zavala/Ikora clue did not
  produce another offer-tail branch, and the immediate `17:15:30..17:17:00`
  selected-account window has zero server `sensor_sense_update` (`0x06`) or
  `sensor_message` (`0x07`) rows. This keeps Xander's affordance on the
  selected-account `sensor_auth_update`/offer-selector path, but does not yet
  identify a general one-bit NPC marker or server-side visible toggle.
- Static follow-up on descriptor routine `0x00e3e54c` explains why the
  selected-account row-field mutations have not become a visible Xander
  toggle. Index `0x82` first builds a temporary descriptor span with constant
  `0x1f4`, extracts the `actions.vectorConversion` tuple from action-object
  offsets `+0x54`, `+0x56`, and flag bit 1 of byte `+0x58`, then calls
  `0x00e3e318`. That predicate first compares the tuple, then resolves a
  nested descriptor/vector through the global descriptor table and calls
  `0x002783e8`/`0x00e33690`-class vector comparison. The pre-selector payload
  field is therefore a selector for an action-object descriptor graph; the
  probable missing live ingredient is the backing materialized
  `actions.vectorConversion`/vector state, not just the raw `body+0x24` index
  or the adjacent scalar words.
- The focused Xander occurrence report makes the strongest row-level marker
  exact inside the Tower window: `+0x2c=0x20da0575` and the final
  `029418000347e0` tail occur only on frame `79684`, immediately before the
  unique `0x15/c802` selector; the following same-family offer materializer's
  header anchors `w10=0x00000640`, `w1c=0x00082280`, and offer tail are also
  unique. This tightens the selected-account offer-state signature, but it is
  still not a general one-bit NPC marker or live visible-toggle proof.
- `tools/analyze_selected_account_state_rows.py` now has `--global-summary`,
  repeated `--summary-word-offset`, and `--only-nonempty` so kind-`0x05`
  Xander candidate fields can be counted across the durable corpus directly.
  Across all tracked captures, selected-account server kind `0x05`
  (`sensor_auth_update`) rows with len `62` include three
  `body+0x24 = 0x20000082` descriptor-index rows, all in
  `20260616-161919`: frame `79358` has no immediate next client request,
  frame `79542` leads 24.5 ms later to an ordinary `0x0f` poll, and frame
  `79684` leads 25.2 ms later to the unique long `0x15/c802` Xander selector.
  Filtering the corpus for final-row tail `9418000347e0` or word
  `+0x2c = 0x20da0575` leaves exactly one row, frame `79684`, with
  `+0x08 = 0x86c0a00b`, `+0x24 = 0x20000082`, and
  `+0x28 = 0xc2100000`. This makes the final Xander pre-selector state
  corpus-unique while keeping it classified as an offer-path signature, not a
  proven overhead marker toggle.
- `tools/analyze_selected_account_materializers.py --family-summary` now
  makes the same-family materializer context reproducible. In the focused
  Tower window, family `0x05401d16/0x40aff800` has four rows: ordinary
  materializers at `17:11:03`, `17:12:04`, and `17:14:21`, and the single
  Xander offer-tail materializer at `17:13:04`. The Xander row is the only one
  preceded by the long `0x15/c802` selector and flips the same-family header
  from ordinary `w10=0x00000620`, `w14=0x4a000000`, `w1c=0x60000000` to
  `w10=0x00000640`, `w14=0x10000000`, `w1c=0x00082280`, with the generic
  offer tail. This strengthens the second-layer vendor-offer target, while
  keeping the original overhead NPC marker/toggle unresolved.
- The same materializer helper now supports `--traffic-root`,
  `--only-family`, and `--only-nonempty`, making the Xander family check
  corpus-reproducible. Across durable captures, the same-target family
  `0x05401d16/0x40aff800` appears in `20260601-195044` once as an
  `other-tail` row and in `20260616-161919` four times
  (`3` ordinary, `1` offer-tail). Adding `--tail-class offer-tail` leaves only
  the Xander `20260616-161919` materializer at frame `79696`, body len
  `1701`, sha `8519d66a`, preceded by the long `0x15/c802` selector. A
  broader offer-tail corpus pass shows other offer families
  (`0xaa00408e/0x4ee2bfff`, `0xac00811c/0x9dc57fff`, etc.), but none share
  Xander's same-target family. This strengthens the second-layer Xander
  offer-path signature; it is still not the visible Tower quest-marker toggle.
- Package-side scans do not expose a direct Xander affordance definition row.
  `tools/scan_pkg_row_refs.py` over `8,905` extracted package rows found zero
  hits for the distinctive final/pre-final Xander constants
  `0x20da0575`, `0x20ca0575`, `0x20ba0575`, `0x02941800`,
  `0x94180003`, or `0x000347e0`. Docker `search_tag_payloads` over the merged
  package set likewise found no definition-sized type-`0x10` hits for those
  distinctive words. The only non-definition hits were broad little-endian
  fragments in large type-`0x05` blobs (`0x20da0575` in five rows and
  `0x94180003` in two rows), while ramp words such as `0xc2100000`,
  `0x82100000`, and `0x42100000` are too common to classify NPC state. Treat
  Xander's marker as selected-account/action-vector runtime state until a
  better package/materialization bridge is found.
- A local-runlog selector sweep adds a useful boundary: exact search for the
  Xander client selector suffix `000000c80200000000000000` finds it in only
  `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl` and in
  none of 506 ignored `.d1/runlogs/**/decrypted_bap.jsonl` traces. This means
  the local Xander injection/probe runs never made the client naturally choose
  the captured Xander offer branch; their visible-negative results are branch
  reachability negatives, not proof that the underlying NPC marker state has
  been decoded.
- An aggregate selected-account offer-family scan makes the same boundary
  easier to audit. Across `captures/ps3/traffic`, the analyzer saw 22
  decrypted BAP files, 608 selected-account `0x15` branches, and exactly one
  focused `offer-tail` family with suffix `000000c80200000000000000`: the
  `20260616-161919` Xander chain `79684 -> 79687 -> 79696`. Across 506 local
  `.d1/runlogs` files, the same aggregate scan saw 916 selected-account `0x15`
  branches and no `offer-tail` materializer branches under the default
  lookahead. This confirms the local live probes did not enter the captured
  Xander offer materializer path.
- The current no-peer Tower replay baseline `tower-solo-gold`
  (`20260608-231701`) does not contain the Xander materializer family
  `0x05401d16/0x40aff800` at all: the selected-account materializer helper
  finds 11 materializer rows, zero with that family, and a focused
  `--only-family 0x05401d16/0x40aff800` filter returns no matches. The peerful
  `20260616-161919` capture still has exactly one Xander-family `offer-tail`
  row, frame `79696`, reached only after the long `0x15/c802` selector. This
  rules out another passive solo-Tower load-time materializer swap as a useful
  visible-toggle proof; the next proof needs a real Xander/vendor interaction
  branch or response substitution keyed to a matching live request.
- `tools/input_examples/orbit_launch_tower.yml` has been retuned with the
  final launch-button nudge from the manual recovery path and now dry-runs as
  a valid 27-step YAML flow. This only proves the script shape and intended
  input sequence; keep using screenshots to verify the next live Tower launch
  until the retuned flow has a successful runtime pass.
- `tools/analyze_selected_account_bursts.py` now groups selected-account
  server rows by the following same-connection selected-account client request.
  In the focused `20260616-161919` Xander window, the three `index=0x82`
  bursts resolve to phases `1`, `2`, and `3`: phases `1` and `2` are followed
  by ordinary `0x0f` polls, while phase `3` is the single frame `79684` row and
  is followed 25.2 ms later by the unique long `0x15/c802` selector. A durable
  corpus run with `--lookup-low 0x82 --branch-kind 0x15` prints only that
  final Xander burst. This is a stronger branch-outcome classifier, but it
  still leaves the visible server-side NPC toggle open because raw selected
  row replay/mutation has not made the client derive the selector.
