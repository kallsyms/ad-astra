# Presentation asset dependencies — October 17

This tools-only pass starts at server revision
`4e7477728ec64e38763280a72814762070f498fe`. It supplies exact installed metadata
joins to the four content lanes. It changes no activity/runtime behavior and
runs no emulator. Full subtitle text, raw packages, extracted resources and
Ghidra output remain ignored research state; no complete transcripts or media
are retained here.

The prior audit's 1,145 non-null uncached F5 targets all exist in the registered
PS3 1.24/TTK package view. The final cohort has 3,845 block-verified tags: 1,145
entity roots, 1,150 components, 1,305 audio descriptors, 55 string banks and 55
English resources, 67 effect descriptors and 67 effect programs, plus one
explicit event-pattern resource. All four extraction rounds passed compressed
block SHA1 checks. This closes the exporter's recognized metadata frontier;
it does not close unknown behavior, original producers or bulk media.

[sequence-metadata.json.gz](sequence-metadata.json.gz) retains root/component
SHA256s, separate trigger/sustained/one-shot namespaces, authored delays,
durations, exact audio/subtitle triples and visual-effect references. It includes
no subtitle text. [controller-parameter-joins.json](controller-parameter-joins.json)
retains all 72 nonempty controller parameter definitions from the prior source
inventory, plus 19 exact empty-table outro definitions. Ordinary/Taken activity
scope and configuration identity remain distinct. Join scene scopes through the
prior [binding inventory](../../2026-10-17-dialogue-darkness-audit/source-inventory/README.md).

There are 1,199 `808007aa` events. Their 1,287 non-null primary/alternate bank
triples resolve 1,159 English strings by exact bank/hash; unresolved hashes stay
unresolved. These are metadata counts, not spoken lines, required starts or a
coverage denominator. Shadow Call's three speech-shaped events have audio
descriptors but lack their IDs in the referenced English bank. Absence of that
join does not make them nonverbal.

The reusable tools are `tools/package_sequence_graph.py` and
`tools/sequence_source_prepare.py`; `tools/package_event_graph.py` now exports
the recognized audio/subtitle/effect edges. The preparation wrapper checks the
manifest view before extraction and refuses failed compressed blocks. The
graph tool defaults to subtitle digests, reports missing dependencies, rejects
wrong schemas and preserves variant/scoped definitions.

## Settled source and native fields

All native inspection used the analyzed ELF SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Its provenance is
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Read-only headless inspection discarded temporary analysis normalization; no
client bytes or saved Ghidra project were changed.

| Source | Established relationship | Remaining limit |
| --- | --- | --- |
| Entity `80800734`, embedded `80800906` | `80800715` component table at+10; event component definition `80800610` | Presence does not establish a mission producer. |
| One-shot `808007aa`, dispatch5 | +24 audio `8080080a`, +28 bank `8080035a`, +2c string hash; second triple at+30/+34/+38 | +20 identity and alternate-selection policy remain unnamed. |
| One-shot `80801f00`, dispatch2 | +20 audio; +24 expression-index list; +2c named-value list | Source context and meaningful music state depend on the controller. |
| One-shot `8080037a`, dispatch0 | +20 direct effect `80801c40`, or context replacement selected by+24; descriptor+0 selects compiled program `80801a6a` | Flags+28, spatial binding and program semantics remain unresolved. |
| F5 descriptor `808026b9` | +58 `808030c9` parameter rows: name+0, choices+4; `80803180` choices contain value hash and resource reference | Tables are not recovered mission input masks. |

Shared native inspection resolved dispatch5 registration through
`00454c70..00454c88`, OPD `018584b8` to `00455008`. Dispatch2 registration
`005f9360..005f9374` selects OPD `0185fbf0` to `005f9548`.
`005f9548` caps the initial named/expression submission at three entries;
`005e962c` simply copies a name/value pair. At `005f9918`, an initial named value
of `811c9dc5` is skipped. The serialized `80801efa` state supplies that sentinel.
No generic priority, heard-history or subtitle-completion behavior was inferred.

`00c8ead4` treats each F5 argument as an allowed-choice bitmask. Referenced
conditions are filtered through `00c8e708`; this dispatches separately for
families58,55,33,32 and5. Some inner eligibility helpers remain unclosed.
`000cdf98` selects the highest remaining set bit or -1. `00c8d7e0` maps the
selected choice to its authored name/value and calls `005f93f8`, which updates
matching active audio event slots. Names and enum values remain opaque.
No bounded existing-name search identified `a26a34dd` or justified renaming its
choice values.

Warmind's retained argument3 for `seq_m_cue2` is independently consistent with
its installed two choices: `4c66e1f7` and `419c2c76`, both qualified by
`82945a01:58:25`. Argument3 admits both; it is not a numeric music-state ordinal.
Later arena controllers have additional choices. Starting them with empty
arguments would supply no named override, and arbitrary all-bits masks would
invent policy.

Global outro roots `80cc3ca1` and `80d56a10` have equivalent event graphs:
`80800691` trigger0 selects `80801f00` one-shot0, audio `80ac2a1f`, duration30,
empty expression list and name `a26a34dd`. Their qualifying mission controller
tables are empty, and the initial named-value sentinel causes no override.
This matches existing captured Warmind/Dark Within no-argument outro use.
The content lane still owns the meaningful earned-finish trigger and must avoid
movie overlap. This is a source/native support boundary, not new audible proof.

Dispatch0 registration reaches `0065d060`; it resolves the direct/context
effect before `00669a9c` creates or reuses an instance. Archive's
`phase_vault_objective02.seq_sparks_panel`, root `80fe15b2`, contains four such
actions in component `80fe15d2`: offsets `704`, `734`, `764`, `794` hexadecimal,
descriptors `80fe15f0..80fe15f3`, compiled programs `80fe15f4..80fe15f7`.
All use context-resource index-1. No panel-position or safe no-source activation
is claimed from those identities alone.

## Checks and handoff

[extraction-receipt.json](extraction-receipt.json) retains the manifest and
exact extraction rounds. [validation.json](validation.json) records graph,
selected-source and check results. Twelve new focused tool tests cover exact
bank joins, no-text defaults, null/missing/wrong-schema targets, malformed CLI
input, source-scope separation, controller choices, fixed effect descriptor
framing and verification-before-extraction. The existing 27 encounter-graph
tests also pass. Independent raw-source checks confirm all 53 new ordinary
strike speech configs match their fixture SHA256 and have empty controller
parameter tables. These checks establish metadata/tool behavior, not playback.

All four content lanes received the exact root/event/hash joins before final
implementation. In particular, these joins distinguished Queen's Ransom's
Variks reflection from lift mechanics, placed Black Garden's return-to-Mars
outro after its cinematic boundary, and identified Wakening's crystal cue by
its installed subtitle hash. Full text stayed in remote ignored scratch.

Remaining work belongs to targeted native observation and original producer
reconstruction: audible dialogue/timing, music masks for later combat states,
visual-effect spatial binding, unknown action payloads and subtitle/alternate
selection. Controller counts and successful dependency extraction are not
substitutes for those checks.
