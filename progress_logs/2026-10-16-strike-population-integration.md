# Ordinary strike population integration — October 16, 2026

The requested follow-up to the four-strike population audit enables reviewed
ordinary ambient populations and identified optional Nexus/Pits encounters.
Three workers own those changes; the coordinating agent reviews source scope,
shared integration, trial isolation, builds and acceptance evidence.

## Frozen candidate 1

Base revision: `170db094dd7991916001e4551be0dbb07d74e16f`.
Source archive SHA256:
`efeeb542328a1225e67c1b2fa65207cbf1726aa4fb0688fa21c5ca2947b244cf`.
Linux AMD64 server SHA256:
`a280f242ec6370d150eb951c6ac34fced216008c699c3d1468e1068c09610af4`.

The source snapshot contains module files, `internal/` and `v2/`, including
new source and embedded data. Each source file was hashed before and after
archiving; comparison against the working tree after validation showed no
production drift. The build uses `CGO_ENABLED=0`, `GOOS=linux`, `GOARCH=amd64`,
`-trimpath` and `-ldflags='-s -w'`. All three native workers received this
same binary, with destination hashes checked.

The initial local broad check was invalidated by insufficient temporary/linker
disk space and historical untracked capture directories containing Go source.
Those artifacts were preserved. A clean remote tree was made from `git archive
HEAD`, overlaid with the frozen source and the three new independent source
fixtures. `go test ./...` and pinned
`go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...` both passed there.
Formatting of the frozen Go sources and `git diff --check` passed. No database
schema, API or inventory UI changed; no push was requested.

## Native scope and isolation

- Ambient worker: ordinary Cerberus garage and Sunless Mausoleum starts.
- Nexus worker: ordinary Nexus, Commons ambient and new upper/cave cohorts.
- Pits worker: ordinary Moon start and Phogoth optional anti-camp cohorts.

Each owns a separate host, network, profile, identity and disposable database.
The emulator/game bases remain read-only; unrelated services and historical
trial profiles remain untouched. Existing full-strike completion evidence is
retained. These checks target the changed allocation/lifecycle boundaries,
not another full completion run or a claim of retail population completeness.

Nexus's initial container GPU capability failure and the ambient trial's
fresh RPCN/local-auth configuration failures occurred before gameplay and
required only isolated harness configuration corrections. They are not server
population defects. Private credentials are not part of this evidence.

## Pits earned continuation review

The coordinator reviewed the exact ignored overlay and database comparison
before authorizing the optional-encounter continuation. The restored state is
the previously earned trial7 revision554 prefix (17kills, zero deaths, gate
complete, Phogoth still chained). The completed fixture's full event journal,
receipts and existing rewards remain intact; only `game_instances` differs,
with append highwater713, current capabilities and fresh scene/observation
state. This does not establish ordinary persistent checkpoint support, nor
re-earn or validate rewards.

The disposable overlay changes only exact304 startup/instance binding, with an
exact authenticated owner/state guard. It is absent from production. Its binary
SHA256 is `f2feaa4e6260c4280263d1b88f57f05e3aeac6c33f56c95cc4ea1ee74d9ac757`;
the stopped/checkpointed disposable database SHA256 is
`e05958114f2fa1f28c9f349d916af70a534b363063d72d4594c22b436ea1062b`.
The historical snapshot and all non-instance tables remain unchanged. Native
monitor entry, enemy allocation, combat and recurrence still require real
observations. The initial cold Moon check uses the normal shared binary.

## Detailed evidence

- [Initial audit](2026-10-16-strike-population-audit/README.txt).
- [Ambient implementation](2026-10-16-public-ambient-population.md).
- Nexus implementation: `progress_logs/2026-10-16-nexus-populations/`.
- Pits implementation: `notes/summoning-pits.md` and its dated population log.
- Independent source contracts:
  `captures/ps3/analysis/20261016-public-ambient-policy/`,
  `captures/ps3/analysis/20261016-nexus-traversal/`, and
  `captures/ps3/analysis/20261016-pits-populations/`.

Native acceptance is pending at this entry; append results after observation.

### Pits fixture authentication corrections

The first restored fixture used the historical RPCN binding and consequently
reached character creation before gameplay. A second fixture changed only the
account display name, which was insufficient: `IssueLogin` resolves a signed
identity through issuer plus numeric RPCN user ID. Both failed trials were
preserved. Neither established encounter acceptance.

The third fixture explicitly remaps the exact historical identity to the identity
already proven by the cold Moon trial. It changes three of 49 tables:
`game_instances`, the original account's `display_name`, and its exact
`rpcn_identities.user_id`; 46 tables, including rewards and event history, remain
unchanged. Stopped database SHA256:
`434821d42ef65568e421caec1e261f12cb8dee9b76db475a7639e077f83c8136`.
The disposable overlay binary remains `f2feaa4e…` above.

Before authorizing another boot, the coordinator required an offline check on a
throwaway copy through the actual `Open(seed=none)`, `IssueLogin`,
`AuthenticateLogin`, `FindRPCNAccount`, `WithAccount`, `SelectedAccount` and
`ListCharacters` paths. It passed with the exact expected account and original
level40/light300 Titan, 713 journal rows and one existing reward. The prepared
trial database remained unchanged by that check. The coordinator reviewed the
receipt and three-table diff before releasing this third fixture. Future earned
continuations must qualify the actual issuer/user-ID resolution before emulator
startup; display-name similarity does not establish identity binding.

### Ambient native result

The ambient lane finished on the unchanged normal candidate1 binary. Independent
native censuses confirmed all ten reviewed Dread Mausoleum actors and both Mars
Rubicon garage cohorts (three plus two actors), with exact descriptor identity,
valid actor/entity ownership and same-owner movement. Real player fire damaged a
visible Legionary on Mars; incoming attacks and ammunition consumption were also
observed. Moon's separate cold Pits run confirmed four actors with measured AI
movement; Nexus's fresh launch confirmed moving/fighting Commons actors. These
checks do not establish native full clears, respawn timing or world reentry.
Focused offline tests cover retained clears/reconnect/shared ownership.

The apparent Mars definition mismatch was an inspection-label distinction:
native resource header[0] names the controller configuration, whose raw descriptor
references the nested candidate definition recorded by the serving catalog.
Both exact identities match; no source guard was relaxed. The native receipt at
`captures/rpcs3/analysis/20261016-public-ambient-native/README.md` retains this
mapping, the ordinary launch selections, assistance and negative boundaries.

A rejected source-lifetime withdrawal occurred during explicit Sunless-to-Orbit
teardown. The same main session subsequently admitted and played Cerberus. It is
preserved as a teardown warning, not a clean teardown/reentry proof. The ambient
worker stopped only its own emulator, helpers, server and client containers;
its inactivity setting was restored. No production change followed candidate1.

### Pits scoped native result

The corrected earned fixture entered Current112 through normal Ready/Started.
Its actual spawn was inside the authored entry volume; fresh F28 occupancy
activated both entry groups. Native censuses resolved the two-actor group and
Shrieker, while the upper group remained inactive outside its 3D volume. Real
rifle combat credited the eighteenth kill (the restored prefix had17) and advanced
one entry category's consumed count. A live attacker pursued after the player
left the volume, consistent with canceling future recurrence without removing
existing threats. A subsequent real solo death cleared camping observations.

The bounded upper navigation attempt reached the horizontal footprint but stayed
below the authored vertical range. It is a negative occupancy check, not positive
upper activation. A relocation guard refused without writes, and it was not
bypassed. Upper positive activation, a full native recurrence and optional
lower-hall combat remain unverified natively; source-backed routing, current
cohort/epoch handling, optional gates and equal-time recurrence deadlines have
passing offline tests.

The final receipt is
`captures/rpcs3/analysis/20261016-pits-populations/entry-native-acceptance-and-limits.json`.
The trial ends interrupted at18kills/1death/14primary; no new completion/reward
claim is made. The vitality helper expired before the player died; a subsequent
restore correctly refused because a playable camera was absent. Emulator teardown
discarded guest-only writes. All four owned trial containers and helpers stopped,
with original profiles/databases/runtime preserved. Production remains candidate1.

### Nexus earned continuation and native result

The original accepted Nexus script was recovered from its historical server
binary and matched the saved script hash. Replaying all4,431 original events
matched the complete saved snapshot exactly (state, seen IDs, pending commands
and revision). The third Servitor was genuinely cleared at revision1717; the
settled earned travel prefix at1720 had7kills/0deaths/3precision/7primary.

A separate derived instance copied this prefix, its journal and receipts while
preserving every original row, the original completed instance and its awards.
Only the derived instance identity and transient scene admission changed; no
optional clears or kills were invented. Actual signed-login resolution passed
offline against the copied account/character. The first private startup overlay
incorrectly assumed the Pits/gameplay common layout and failed before world entry.
It was replaced with ordinary Nexus startup and cold-only earned-objective
projection. The actual admission, publication and sensor-snapshot serialization
paths then passed, along with exact restoration and later reentry checks.

Final private overlay SHA256:
`3fbf19b6a9ad80fd9d780ce190652da45f22e28860860139da42645c49ec100d`.
Private binary SHA256:
`c75586d1860bcd0d05084c16c5a06bb7b64616605fe83e4f9dd19ce7ce9ef742`.
Fresh derived database SHA256:
`12003ad9a475c907ae1dd4321af4a6ceda9a53aef2802718c391e9a15471231d`.
Raw earned snapshot SHA256:
`f94f47b53979bccdd8be5b9225b4e372125298096f45e8a155f26f338cb88f64`.
These private bootstrap files are absent from production.

Actual Current56/camera4 admitted all five new upper groups with native counts
4/1/1/1/3, matching the source-qualified finite population policy. Owned actors
occupied the intended walkway/rifle/melee/Shank firing areas. One real controller
super killed three melee Vandals; a later real rifle burst killed a Shank.
Native combat receipts, statistics and durable optional clears corroborate both
cohort families. Final stats were11kills/0deaths/8primary/3precision; the earned
Servitor gate remained complete and phase remained travel.

The normal cold Commons trace independently confirms positive allocations for
all five reviewed ambient slots; two later terminal counts occurred without
owned kill credit. Those are not claimed as player kills or world-reentry proof.

Travel toward the cave repeatedly failed unchanged posture/physics guards before
position writes; failed attempts were not bypassed. The worker stopped after
bounded cover/combat qualification. The four cave groups have source/routing and
mission behavior checks, but native cave allocation/combat/reentry remain
unverified. Upper-group runtime acceptance does not fill that separate gap.
See `progress_logs/2026-10-16-nexus-populations/README.md` for the scoped receipts,
assistance, failed private bootstrap and final teardown.

### Final integration status

All three lanes finished and stopped their owned emulator/server/helper processes.
Nexus's native summary is
`captures/ps3/analysis/20261016-nexus-traversal/native-review.json`, with original
kill/squad bodies, qualified routes and hashed evidence alongside it. The cave
native gap remains explicit. Historical/unrelated containers were preserved.

The final production source manifest still matches candidate1 exactly. Thus the
passing full Go suite and pinned staticcheck cover the implemented tree; only
notes, routes and compact evidence were added afterward. Final catalog/evidence
JSON review and `git diff --check` passed. No private bootstrap or diagnostic
flag entered production. No commit or push was performed.
