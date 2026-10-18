# Earth, Moon and Dark Below population audit — October17

All13 assigned gameplay scenarios have independently complete declared F1/F2 scene rosters and candidate definitions. The full inventory has4,748 occurrence rows, including fixed-actor parents, private groups0/2, private group1 and public group1. Completeness here describes those registrations and candidate lists; it does not mean complete entity, AI graph or retail scheduler recovery. City arrival and cinematic profiles have no added combat scope.

`full-roster.csv` preserves every row, source/configuration/candidate hashes, exact parent joins, service registration and review decision. `source-pins.json` pins the scenario and descriptor/definition inputs. `builder-output.json` retains actual pure production-builder results, explicit cold-path limitations and source hashes; positive output does not prove event reachability or native actors. `guide-evidence.json` records original-game activation order and contradictions. The shared verified source receipt is `../shared/verified-source-receipt.json`.

The table counts squad controllers in groups0/2. Enabled fixed actors are joined to their parent squad, and still have separate F2 rows in the CSV. Helpers, transports, alternatives and unknown authored controllers remain in the denominator; these are not retail completeness percentages. Resource group1 in a private scene remains primary-owned and is separately counted in each activity JSON.

| Activity | Source F1 groups0/2 | Builder-positive F1 | Source F2 groups0/2 |
| --- | ---: | ---: | ---: |
| A Guardian Rises | 51 | 32 | 52 |
| Restoration | 17 | 6 | 8 |
| The Dark Within | 22 | 15 | 16 |
| The Warmind | 27 | 20 | 8 |
| The Last Array | 54 | 15 | 9 |
| The Dark Beyond | 53 | 9 | 21 |
| The World’s Grave | 27 | 6 | 32 |
| The Sword of Crota | 35 | 10 | 15 |
| Chamber of Night | 27 | 10 | 4 |
| Shrine of Oryx | 71 | 10 | 7 |
| Fist of Crota | 62 | 17 | 46 |
| Siege of the Warmind | 79 | 55 | 70 |
| The Wakening | 106 | 75 | 35 |

Two bounded changes are offline-ready. Last Array adds seven ordinary Lunar upper controllers on first fresh search-phase admission, with finite optional clear/reentry handling. Shrine splits the four already implemented optional Sardok groups into initial and two damage-triggered releases; later core authority retires them. Neither change adds a mandatory kill gate. Required mission completion/reward/native evidence from the prior story rollout carries forward. See `last-array.json`, `shrine-oryx.json` and the dedicated mission notes for exact contracts.

Last Array has75 omitted group1/private F1/F2 registrations and Fist has73 in side scenes. The complete source rows exist, but the selected normalized mission catalogs omit them. `PrimaryHostsPrivateAreas` makes these primary-owned; world-catalog metadata does not publish them. Availability and retail activation are unresolved, so this audit records the concrete retention gaps without enabling them. Every other unactivated row remains explicitly unknown when the original trigger or normal/variant membership is not recovered.

Validation ran on an isolated epyc2 copy, preserving the shared candidate1 baseline. Latest `GOMAXPROCS=4 go test ./v2/internal/game ./v2/internal/bap -run "LastArray|ShrineOryx" -count=1` passed (game0.550s, bap6.510s). Affected `staticcheck@v0.8.1` passed with its required Go1.26.9 toolchain. The reusable generic builder probe and the custom legacy probe passed. JSON/CSV source accounting and `git diff --check` passed. Full integration checks belong to the coordinator; no commit or push was performed.

Native checks remain pending for the added Lunar allocation/movement and changed Sardok reinforcement timing. No emulator reservation was used. Shrine still has no full-wipe checkpoint policy; its new tests cover observation replacement, finite clears, current generations, reentry and conservative legacy optional-state handling, without claiming that separate checkpoint boundary. Older boss snapshots did not record optional minion clears; their unknown cohorts are suppressed on restore while required progression is retained.

Reproduce source comparison with `tools/population_roster_audit.py compare`; use `probe-requests.json` with its `probe` mode. The custom `legacy-probe.go.txt` calls existing Guardian/story builders plus Restoration and Warmind first-entry annotations. `review.py` formats the complete raw rosters and comparison into these reports. Probes inventory capabilities, including deliberately selected earned snapshots; they do not simulate prerequisites.

The initial source pass lacked the older mission extraction roots; the verified
dependency closure resolved those inputs instead of calling them empty. The
generic probe also could not measure the custom legacy adapters or Warmind's
initial pipe demand, so an explicit pure-builder/default-annotation probe was
needed. Two temporary probes briefly overlapped in one isolated checkout and
one failed when the other removed its temporary Go file during vet; sequential
reruns passed. Future probe orchestration should serialize every temporary test
mutation within a checkout, including custom probes. No native or production
behavior was inferred from those setup failures.

October17 guide-review follow-up adds a third bounded change: Restoration now
routes its existing qualified Riksis actor observer and earns two optional
fixed-Vandal refills at positive BODY10/6. The earlier guide evidence's
unqualified-observer assumption is superseded. Free-slot queuing is explicitly
reconstructed from native clear-before-refill ordering; individual clear
retirement, separate initial required facts and legacy suppression preserve
progression and replacement snapshots. See `restoration-followup.md` and
`restoration-builder-followup.json` for the independent32-packet hardware pin,
current source hashes, actual builders and remaining native boundary. The
complete roster still has4,748 occurrence rows; Restoration reuses its existing
six activated F1/four F2 rather than adding source rows. Latest combined focused
checks pass: bap7.105seconds, game1.540seconds. Candidate2 natives remain
unchanged, and the new Restoration refill allocation/timing awaits candidate3.
Affected-package `staticcheck@v0.8.1` passed with Go1.26.9. Current source pins,
JSON/CSV accounting, Go formatting and `git diff --check` also pass.

October17 independent review corrected Restoration's initial-parent and scope
boundaries before candidate3 release. Original parents4/6/8 keep their omitted
generation and use exact owned initial-constructor freshness/active→clear;
refills require the real received restarted generation. Actual constructor plus
the full original C06 sequence passes. Scopes now include transport session ID,
reset unfinished original as well as optional groups, and preserve earned clears.
Latest combined checks including Warmind pass: bap12.989seconds, game4.257seconds;
affected staticcheck also passes. The addendum in `restoration-followup.md`
records the reviewer findings, corrected tests and explicit initial highwater and
native same-session reentry limits. Native refill validation is still pending.
