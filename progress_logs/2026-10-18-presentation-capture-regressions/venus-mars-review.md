# Venus/Mars capture-policy review — 2026-10-18

The executable cases use the registered JavaScript runtime, mission input
adapter, durable projector and actual selected-account writer. Original C12
Ghost pairs and complete C06 batches are retained. The cases start at explicit,
already earned cutoffs; they do not reproduce a whole mission's earlier combat
or travel. The October 17 source3 controller reconstruction is the comparison
baseline, not the oracle.

## Provenance and bounded coverage

Canonical executable fixtures are
`v2/internal/bap/testdata/retail-presentation/ishtar-brackets.json` and
`v2/internal/bap/testdata/retail-presentation/venus-mars-brackets.json`.
Each retains original input/output bytes, whole-inner and record SHA256s,
compound connection/frame/record IDs, clocks and Director qualification.
Their corrected exports derive from tracked hardware pcaps:

| Run | Original pcap SHA256 | Corrected export SHA256 |
| --- | --- | --- |
| `20260728-122404` | `f2f5efa5604d9691d7b59fdde831d2f83501de7d8d600cf8fa7dcb92bca45c1e` | `e5d7e42b8427541cfdec3f14877035aa7b95c5bad059f0707813e242a0df1897` |
| `20260730-222358` | `e01a0b16e1514e08bcdc49bf2489ea6610de65557fa6676a0ce5e2476277428a` | `34c0ed6b95161003f9125a467bb09faee10e79b7df38c8c731b3077ebc02b35c` |

Paths are `captures/ps3/traffic/<run>/traffic.pcap`; full corrected exports and
session material remain outside these compact fixtures. Connection numbers
are source coordinates. Eye and Spire have public input and primary F5 output
on different connections; this is not connection renumbering.

| Activity | Original input → F5 evidence | Executable coverage / limitation |
| --- | --- | --- |
| Ishtar Collective, ordinary184 | July28 primary2: analysis16235 → registry`7e8804eb` F5:11 at16241, fresh Start3236/header3237, +1.121323s | First analysis and duplicate suppression pass. Prior F12/map21 and enabled phase02 identify the cutoff; earlier core recovery is outside it. |
| Eye of a Gate Lord, ordinary190 | July30 public16 scan31865 → primary14 registry`3854b365` F5:8 at31874, Start1973/header1974, +1.354980s | Scan starts8 and does not start9; duplicates do not repeat. Exact public F1:19 minotaur count is positive31692 then newer zero31798 before scan; no kill guard was weakened. |
| Garden's Spire, ordinary197 | July30 primary24 wake59855 → registry`3d68033c` F5:1 mask3 at59857 (+.852662s), then F5:30 at59866 (+3.854934s) | Prior captured music mask1 is explicit. Update retains Start7652 while header7653→7909, precedes voice30 (Start7938/header7939), excludes32, and retains age on refresh. Earlier mask1 producer and exact voice delay remain unresolved. |
| Exclusion Zone, ordinary193 | July30 primary20 vent38307 → registry`11b7a83e` F5:8 at38318 (+3.352923s); control38376 → F5:11 at38383 (+1.544824s) | Both distinct accepted interactions and duplicates pass. Earlier admission/combat are outside the map18 cutoff. |
| A Stranger's Call | July26 primary15 has13 observed starts | Fifth activity assigned; bounded causal-input fixture and executable comparison pending. |

These are bounded producer/order/native-age regressions. The response assertions
place publication after its accepted input and within the observed retail
response bracket (one sensor tick tolerance). They do not claim identical
subsecond scheduling or audio playback completion. No travel interval is a
production timer.

## Supported corrections

Eye's accepted scan now starts `md_vn07_010_40` (index8). The prior reconstruction
started `md_vn07_010_50` (index9) prematurely. The old policy fails the real
registered-adapter case with actual9 versus expected8; the corrected policy
passes, including explicit absence of9 at that boundary.

Later9 is genuinely observed at31939, Start2064/header2065. Its fresh activation
is91 sensor ticks after8, while the packet gap is9.208868s. Original S02 and
the native world-clock decoder establish100ms ticks for this source. Installed
root`80fe1b71` has outer delay0 and authored duration1.948000073s; that does not
explain a9.1s activation gap. Later9's producer remains unresolved; no inferred
completion or10s timer was added.

Spire's accepted wake now selects `seq_d_o3_s08` (index30) and emits the earned
warbase music mask3 before the voice. Root30=`80d00a81` and root32=`80d00a83`
are distinct authored lines with explicit null alternates, rather than aliases.
The captured ordinary branch, not a subtitle-based guess, selects30. The old
policy fails with voice32 and missing mask3; the correction passes. Music
restoration is state-derived after the earned wake, using the same marker so
native activation age is preserved. It does not invent an earlier mask1 hook.
Exact package joins are retained in
`progress_logs/2026-10-17-presentation-pass/assets/sequence-metadata.json.gz`.

Ishtar and Exclusion need no production changes for these four tested cues.
Ishtar additionally has fresh analysis11 after actual capture resets
(17557→17563, native epoch1; 19096→19106, epoch2). That exposes a possible
conflict with an activity-wide narrative latch, but reset/death causality is
not yet reconstructed into an executable case. No speculative rearm was added.

## Harness scope and validation

The auxiliary cutoff now establishes the admitted local membership Current
with the same peer owner as its issued service token, then uses the existing
public-scene claim. Setting only the primary wire's Current did not authorize
public input. Production guards and complete original batches are unchanged.
`TestRetailPresentationAuxiliaryCutoffRetainsOwnershipGuards` removes either
the membership/resident reference or the matching public owner; the original
whole C06 is rejected without observation/cue publication in both cases.

Remote focused validation on a3950x, owned checkout
`~/d1-presentation-pass-20261017/ttk-special-code`:

- Four retail mission cases plus the auxiliary guard test:5 top-level tests,
  2 negative subtests, PASS1.671s.
- Related real game scripts/presentation policy:29 top-level tests,
  50 subtests, PASS.798s.
- Related BAP adapters, startup and source/constructor checks:54 top-level
  tests,164 subtests, PASS3.412s.

Small source deltas remain uncommitted. This lane has not launched a native
trial for the capture-regression pass. Full coherent validation belongs to the
coordinator after all lanes settle.

## 2026-10-18 final addendum: fifth activity closed

A Stranger's Call is now covered by two executable bounded cases in canonical
`earth-moon-july-brackets.json`, segments `strangers-call-public-interaction`
and `strangers-call-second-sensor-gap`. Original selection qualifies ordinary181,
hash`caa57e48`/type`648999f4`. July26 pcap SHA256 is
`a781c33a5e7dc15e4a6b43381db849342ca8c33031f0780cc30cb0b25da16e7e`;
corrected export SHA256 is
`b765d8e7d40af5b03039808da617b5117d952712ee64072533152b86b7727b4b`.

Public16's first sensor scan61815 → primary15 F5:9 at61821 passes unchanged.
Second sensor scan62404 → F5:11 at62410 initially failed because source3 emitted
12 immediately. The correction selects `md_vn01_010_80` (index11) at that accepted
scan and removes premature12. Both original full-input cases now pass with
duplicates suppressed and no extra controller among9/11/12.

Original11 is fresh Start2244/header2245, +1.300975s after scan. Later12 is fresh
Start2316/header2317, +8.401566s after scan:72ticks after11. Installed11 root
`80fe1206`/component`80fe121d` has zero outer delay, duration3.240999937s and
audio/subtitle hash`96dc70bb`;12 root`80fe1207`/component`80fe121e` has zero
outer delay, duration5.464000225s and hash`7ce1a5b6`. These are distinct lines;
the duration does not establish the later7.2s producer. Later12 remains
observed but unresolved, with no timer added.

The earlier pending Stranger table entry is superseded by this addendum.
All five assigned activities now have bounded real-runtime cases. Ishtar's
reset/replay issue remains explicitly unresolved; no further lifecycle RE was
undertaken for this pass. The sixty selected narrative controllers keep their
count, with three source-qualified replacements (Eye9→8, Spire32→30,
Stranger12→11). Spire's separate earned music-mask policy adds its exact music
controller without expanding the narrative whitelist.

Final focused remote results: BAP60 top-level/168 subtests PASS3.699s, including
the five retail activity tests and two auxiliary guard witnesses; game31
top-level/50 subtests PASS.844s. Formatting and scoped diff checks pass.
`venus-mars-owned-files.sha256` pins the eleven lane-owned code/test leaves.
Shared harness and canonical raw fixtures remain under their original owners.
The independent original-oracle integrity test also passes (.303s package
time); all eleven remote tested leaf hashes match the local manifest. Final
workspace `git diff --check` and new lane-file whitespace checks pass.
