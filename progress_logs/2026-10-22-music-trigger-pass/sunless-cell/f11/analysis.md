# Source, audio feedback and final policy

## Ownership correction

The first music candidate used the source-linked but unmatched legacy F5 cue0/1.
A full family scan subsequently found ordinary mission F11:16 `ms_pandora`, missed
by the earlier name filter and F5-only bundle. Its config81276ab2 is consistent
across ordinary source objects81276473/812767f8/81276a45/81276a47. The final source
uses only F11; the original F5 candidate, four tested file snapshots and all prior
reports remain preserved for history. No alternate legacy score producer runs
beside F11.

Config SHA25621140698953a1af350af84f24b313da18c6a755f81f11d944a209e8e48f93175
contains initializer8080307e at380, derived view808031e2 at404 and authority80803116.
One configured parameter a91a199e has ten null-predicate rows. All rows reference
descriptor81276ad2, bank81276ad4. Row triples select Switch4a467c68; their second
and third words are group/value, not event IDs. The played tree320fc7cc additionally
requires State556e3739=2ca33bdb. The required State remains an explicit native
playback limit.

Native initializer-relative +54/+58/+5c are flags000003fe,
Stated72f1b3f and active6277173e. Row0 is inactive; rows1–9 active. Native inactive
value is2ca33bdb. A complete [0] vector closes the handle. Empty vectors are unsafe
because the consumer reads the configured count. Same-descriptor row changes
update the existing playing handle without a restart. There is no sequence marker
or server StartTick to invent. Constructor, selector, active flags and close proof
are in the sibling shared-f11-native/native-contract.json; it pins ELF
c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8 and patch manifest
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.

The branch map/clip and playlist exports are under shared-f11-audio. All five new
banks passed corrected wwiser and independent raw version89 big-endian tree/ID
checks, and all63 unique WAVs decoded. Sunless has15. The two Sunless descriptors'
legacy F5 banks share no exact bank or decoded WAV hash with this modern bank.
An unplayed outer switch retains unresolved leaf65536; the actual Play event
fbf1fa5a targets320fc7cc directly. No global-init/bus playback oracle is claimed.

## Recordings and reviewed passages

ETfPdyxnD34 and aulT5TxiYuQ are complete TTK-era original-strike recordings;
platform and exact installed patch remain qualified by the shared intake. Source
hashes and clocks are preserved in reviews.json. No driver clock is registered to
source time. The89 earlier phase-review frame times plus new arrival/late-boss
windows total146 distinct reviewed times. Frame hashes and remote paths are under
frames/; bulk media stays remote.

Arrival: primary35–55 is loading, playable Mausoleum60, Founts115. Secondary is
playable50, traverses/fights75–105 and enters Founts115. Decoded151663957 has23
landmarks/null2 at primary72.42–123.07 and41/null2 at secondary63.65–127.94. Its
source row0 has a finite single-pass playlist and a107.14s full asset, trimmed at
its start. First owned playable admission is a practical inferred trigger; no
precise onset is assigned from extrapolated file-zero. The bed crosses the region
boundary, so entering Founts must retain its existing descriptor rather than close
or replay it. Both Rune-room arrivals are much later than that finite bed.

Rune/defense: previous dense windows show first/second Ghost interactions before
Taken defense (primary second hack325, Taken415–505; secondary second hack470,
Defeat Taken600).148809 has8/null2 over primary691.00–702.82 in the later approach
and8/null2 over secondary618.95–637.09 during Taken defense; its source rows2/6
share this cut. The earlier primary428–447 candidate has only5 landmarks and stays
unresolved. The chosen row2 [4] is the smaller supported branch. Row6 [64] is the
strongest alternative: it shares the central material and adds a separate layer.
There is insufficient evidence to invent an extra state or combine all choices.

Late defense:6250599 has a short14-landmark fragment at primary512.74–514.88
(reference1.00–3.15), after visible Wizard combat505 and before Track Darkblade520;
secondary has10 at763.29–765.41 (reference87.03–89.11), after the late Taken combat
frames740–760. These short fragments remain unresolved as exclusive identities,
while the longer boss passage independently supports the decoded file. Source
row4 [16] contains full/trimmed6250599 material; row5 [32] is another trimmed
arrangement. The selected final-cohort transition is a lower-confidence event
reconstruction using the existing authored cohort, not evidence for a retail
four-wave count or an elapsed delay. The strongest alternative keeps row2 through
defense; another switches later near the terminal. No new wave/gate is added.

Rune and post-defense travel use explicit [0] to release this strike's score
handle outside the chosen earned combat scope. This is not inferred world silence
from weak matches. The known initial bed is finite and has already finished in
both recordings before Rune preparation; the later combat is admitted by actual
interactions, and travel follows an earned clear. Other native ambience/voices are
not muted or graded. Retaining combat farther through travel is a plausible
alternative; the implementation instead closes the owned combat handle and earns
the approach branch again at Crypts admission.

Crypts: primary guidance/entry565 precedes the owned pit drop705; secondary
approach820 precedes drop1055.61330076 has18/null2 at secondary932.77–951.88, and
148809 has8/null2 at primary691.00–702.82. Multiple rows share these cuts, so row2
at Crypts admission is a moderate inferred policy, not exact callback recovery.
The alternative admits it on a later Shrieker/combat boundary; the existing bridge
callback can be too late to explain the secondary approach passage. No callback,
health threshold, mask or timer is invented to force alignment.

Darkblade: primary Enter Cell700, drop705, floor710, Defeat Darkblade715 and boss725;
secondary drop1055, floor1060, Defeat Darkblade1065 and boss1100.129326408 has ten
coherent landmarks/null2 at primary716.41–720.42, reference9.94–13.96. In this bank
it is unique to row7 [128], whose playlist continues through6250599 and18767750.
6250599 has20/null2 over primary749.80–803.87.18767750 has17/null2 over
primary836.38–855.52 and97/null3 over secondary1231.49–1357.69. The latter plays
while Darkblade remains visibly alive through1340, with the terminal by1360.
Primary boss is alive830 and terminal by840. Thus the shared row7/8 late material
is not by itself a victory onset. Row7 explains the admission clip plus subsequent
cuts; row8 lacks the initial129326408 and6250599. The native playlist owns the
progression, without server health switches or a fitted duration.

Victory: row9 [512] has choicehasha1ed3a41, an exact conventional FNV1("victory")
hash candidate, and a distinct finite playlist using21105313/57092283.57092283 has
no supported waveform positive in either recording. The actual proven Darkblade
terminal is the source-backed inferred trigger, with the strongest alternative
retaining the boss tail until a later native ending callback. The implementation
selects the authored row on the existing descriptor; native transition rules and
tails remain intact. It does not close/restart, fit a server timer, or claim that
generic [0] plays a stinger. This ending selection remains a lower-confidence
waveform-unconfirmed reconstruction.

## Lifecycle, migration and feedback

The ordinary constructor explicitly supplies one zero mask for ms_pandora. Sword289
uses the pre-existing base constructor and cannot emit ordinary music commands.
The initial bed can start only while the existing first-admission flag is pending,
or continue while the already-owned music stage is arrival. Evaluation precedes
consumption of the arrival VO flag. Normal Mausoleum→Founts keeps the same handle;
committed departure closes it, and later return or an already-arrived old save
cannot gain a fresh finite intro. Accepted wipes release; retry does not invent a
new initial bed. Defense must re-earn both Rune interactions, and boss retry must
re-earn descent. Ordinary non-wipe death retains the current music selection.

A real terminal sets musicVictoryEarned; only that earned ending may restore after
completion. An old completed checkpoint without the fact cannot acquire a new
historical victory. Same-mode refresh and VM reopen reassert the complete vector;
supported primary replacement retains its exact masks. Actual native playing age
is not exposed by F11 and is not fabricated as a server clock.

Twenty-eight focused top-level tests pass, five of them permanent Sunless music
checks. The full route has23 steps/six gameplay assertions. Before and removal
controls still reach Results with no F11 requests, while the actual writer check
fails; final restored output is [1],[0],[4],[16],[0],[4],[128],[512]. Seven F5 VO
emission rows are byte-for-byte equivalent to the VO-completed baseline driver
records. Prior native boss terminal/reward and Sword/ordinary regressions pass.

All336 candidate peaks plus two unmatched source searches remain in the ledger.
Nine decoded-content observations are explicitly supported, with branch/onset
ambiguity retained. Generic feedback leaves all nine F11 controller semantics
unknown before/after/removal, and329 unresolved/unmatched rows unscored. A separate
necessary source-vector audit finds0→9→0 supported observations with some source
branch in the emitted complete masks; that is command/media reachability, not a
claim about the selected native branch at the audible occurrence. Required State,
audio-handle acceptance, clock registration and precise callback timing remain
unobserved. No RPCS3 or live playback pass, variant parity or full-repository CI is
claimed.
