# 2026-10-15 Results HUD audit

Audit only: saved screenshots, durable receipts, current source and bounded
retail research. No gameplay trial, emulator control, server launch, progression
edit, implementation change, commit or credential access. Inspected working
HEAD `621ca384966428aef509586d6265f70e4d47c9e3`; existing unrelated work was
preserved. This log owns only its own path.

## Findings

| Surface | Actual saved presentation | Intended comparison and disposition |
| --- | --- | --- |
| Crota finale rewards | ACTIVITY REWARDS has two empty reward placeholders. Swordbreaker is visibly present in character inventory at 220 Attack; the durable Finale receipt grants it and two Radiant Shards. | Inventory delivery is established. Retail evidence does not establish that these encounter drops must also appear in the later mission reward tiles. Treat the prior note's categorical "presentation gap" as **unproven retail parity**, not a missing-loot defect. |
| Crota finale kills | Results KILLS is **0**; the accepted receipt/progress log records **18 durable kills**. | A real historical stats presentation mismatch. Checkpoint entry cannot explain an already nonzero saved counter being shown as zero. The current completion path reasserts saved stats before Results; that later source correction is relevant, but a current native raid pass is absent. **Historical defect; source correction present; native resolution unverified.** |
| The Black Garden | Results columns explicitly read **KILLS / PRECISION KILLS / DEATHS**, with **26 / 0 / 0**. Final saved stats are kills26, primary17, precision0, deaths0. | One original owned native death is independently decoded. Deaths0 is incomplete accounting, already present in persisted state, rather than a wrong Results column or display-only defect. Exact continuations preserve the earlier zero. **Confirmed historical omission; current public-manager ingress gap likely remains.** |
| The Garden's Spire | Same labelled columns, **63 / 1 / 0**. Saved stats are kills63, primary4, precision1, deaths0. | One unsafe-hop Misadventure was visually recorded by the original reviewers and has an owned native death incident. This was a single normal session with no checkpoint/source restart. **Confirmed historical omission; current public-manager ingress gap likely remains.** |

The stats defects have moderate severity: they misreport the played activity,
including apparent death-free results, while the reviewed completion/reward
transactions remain separate. The raid tile observation has no justified defect
severity until retail repetition behavior is established.

## Screens and evidence read

Images were actually opened with `view_image`:

- `captures/rpcs3/analysis/20261007-crota-review/crota-terminal-results.jpg`:
  generic ACTIVITY REWARDS, KILLS0, two empty placeholders.
- `captures/rpcs3/analysis/20261007-crota-review/crota-terminal-swordbreaker.jpg`:
  SWORDBREAKER inventory tooltip, Shotgun, Legendary, 220 ATTACK.
- `captures/rpcs3/analysis/20261007-crota-review/crota-terminal-orbit.jpg`:
  ship and SET DESTINATION after departure.
- `captures/ps3/analysis/20261014-black-garden-native-completion/earned9053/black201-results1.jpg`:
  labelled Results26/0/0 with empty reward placeholders.
- `captures/rpcs3/analysis/20261013-gardens-spire-native-completion/screens/gardens197-results-check60.jpg`:
  labelled Results63/1/0 with empty reward placeholders.
- `captures/rpcs3/analysis/20261013-gardens-spire-native-completion/screens/results197-after-held-release61.jpg`:
  despite the filename, this is the ship/SET DESTINATION Orbit screen.

No death screenshot was present in the compact packets inspected. The actual
death findings use the independently reviewed native incident bodies and the
original reviewers' explicit visual-death observations; this audit does not
claim to have viewed their remote bulk recordings.

The Crota acceptance is the October8 terminal-path trial, not a complete raid or
full-health boss fight. Its earlier offline Resume5 fixture sets Finale entry,
not kill statistics. The user-authorized BODY1.0 to0.01 precondition is explicitly
nonlethal; ordinary gunfire and Sword input produce the accepted boss terminal.
`crota-terminal-acceptance.json` records the distinct
`encounter-reward/finale` grant, empty-item `mission-complete` receipt,
weekly-credit consumption, checkpoint clearing and unchanged inventory/receipts
after Orbit. The progress log at
`progress_logs/2026-10-07-crota-completion.md` records the18/0 mismatch and says
the original bounded review found no Results-preparation stats reset.

The story acceptance receipts are:

- `captures/ps3/analysis/20261014-black-garden-native-completion/independent-final-review.json`
  and `earned9053/independent-decode-moon/independent-decode-review.json`.
- `captures/rpcs3/analysis/20261013-gardens-spire-native-completion/independent-final-review.json`,
  `state-and-award.json`, `independent-independent-native.json.gz` and
  `independent-independent-milestones.json.gz`.

Both death bodies have event tags `[606,1165,1662,2658,2184]`, subject kind1,
subject/victim character `2000000011f35ec8`, and an unowned attacker. They are
actual native player-death reports, not inferred enemy deaths or assistance
counter edits:

| Mission | Original death location in evidence | Exact decoded evidence |
| --- | --- | --- |
| Black Garden | `normal-first` frame4012, connection3, time1791929312.7062635; the latest preceding primary player change is frame3812/content ordinal1. | serial`1c4a3192`, payload176bytes, schema`80803023`,1405bits; payload SHA256`32458152c8be60df3d132f4c9e5ed631a41b8cadd752ca653579323bc4c66047`. See `earned9053/independent-decode-moon/complete-selected-decode.json.gz` and `earned9053/normal-first-complete-safe-inners.jsonl.gz`. |
| Garden's Spire | frame1433, connection2, time1791878768.6221242; primary frame1435 still reports content ordinal18. | serial640416257, schema`80803023`,1437bits; complete inner SHA256`fd6048fd64060b7e8ed5b70f8f79746c20758f1ebd1634bbc2ce436dd9ade5cf`. See `complete-native-inners.json.gz` and `independent-independent-native.json.gz`. |

Spire's positive BODY assistance and the independently unproved preboss2
real-attack finish do not establish an additional player death. Neither is
counted here. The unsafe-hop Misadventure is counted because an actual native
owned player death occurred, even though diagnostic travel caused it.

## Current source discriminator

The preserved story deaths occur on separate public-world connections. Current
code explains how such a death can fail to reach mission accounting:

1. `v2/internal/bap/authored_strike.go:273` gives a public-world manager a mission
   socket only for a scene with an applicable sourceRole2 or ReportRole2 binding.
   `gardens_spire.go:122` gives Barrens18/Current144 only its primary player
   binding; there is no role2/reportRole2 trigger, interaction or cohort there.
   `black_garden.go:136` likewise has no such binding for route1/Current8, the
   primary content ordinal immediately before its preserved death.
2. `story_generation.go:416` permits those public scenes to retain an ambient
   manager with no authored mission socket.
3. `story_generation.go:142` then handles an unbound source through
   `publicEventInput` and returns `ambientQuestKillInput`, bypassing `a.input` and
   its `missionCombatInput` call.
4. `quest_ambient_combat.go:15` rejects `a.game != nil`; both story activities
   have a scripted game. This ambient observer also only commits quest kills,
   not mission deaths. `publicEventInput` does not supply mission-stat accounting.

This is a surviving path-level gap, with strong consistency with the saved
evidence. Exact historical C03/service lease roles cannot be requalified from
the compact exports because service/auth headers were intentionally omitted.
Therefore the specific original routing cause is a high-confidence inference,
not a claim that the missing private trace has been re-audited.

The downstream parts do account for admitted deaths:

- `mission_stats.go:25` classifies tag1662 plus matching owned victim as death;
  `combat_incident.go:160` supports the independently decoded80803023 tail.
- `v2/internal/game/scripts/mission_common.js:20` increments `state.stats.deaths`
  and emits `activity.stats`. Both story scripts call this handler before
  completion. Their checkpoint interruption policies do not remove the count.
- `mission_stats.go:181` publishes kills at0, precision at18 and deaths at20/22;
  the story Results column labels and saved values agree with that projection.

Black Garden's first earned continuation already froze deaths0 at revision179.
The gate continuation release explicitly retains five kills/one primary/zero
deaths and discloses the earlier unpersisted death. Later revisions183,187,6563
and9053 preserve that state while adding genuine play. Its completed9053 ending
recovery disables gameplay inputs/Resume and preserves all earlier journals,
receipts and rewards. These restores carry the existing omission; they do not
explain its original loss. Spire independently demonstrates the same issue
without any continuation restore.

For Crota, current `mission_stats.go:247` uses the admitted scoreboard key
instead of the story registry. `mission_completion.go:88` additionally
reasserts saved stats before awards and Results retries. The latter was added in
commit `049f2a49` on October11, after the saved October8 screen. Current source
therefore addresses a relevant zero-scoreboard/re-admission failure mode. The
saved evidence does not prove that this was the raid screen's sole cause or that
the current native raid presentation now displays18 correctly.

## Retail comparison

The bounded research deliberately used Destiny1/2014–2015 material rather than
Destiny2's later Crota reprise or Age of Triumph loot tables:

- [Raid End Screen, original Destiny discussion](https://gamefaqs.gamespot.com/boards/716732-destiny/71198296):
  contemporary firsthand accounts distinguish already-earned Crota loot from
  later stats-screen/orbit exotic presentation and reject an additional
  completion-screen roll. The reports are not an authoritative exact tile spec.
- [Bungie forum, September2014 raid-completion discussion with 2015 replies](https://www.bungie.net/en/Forums/Post/69960273?page=0&sort=0):
  firsthand reports describe delayed raid stats and rewards already received
  when leaving after boss completion. The retired help article linked there
  was inaccessible; its contents are not claimed as reviewed.
- [Official Destiny1 PGCR API reference](https://www.bungie.net/d1/platform/Destiny/help/HelpDetail/GET?uri=Stats%2FPostGameCarnageReport%2F%7BactivityId%7D%2F):
  confirms Destiny1 has a post-game report endpoint, but does not specify these
  client tile mappings or environmental-death handling.

These sources support separating earned loot, later presentation and reward
eligibility. They do not prove that Swordbreaker/Radiant Shards must populate
the two Results tiles. A retail-equivalent saved video/capture showing the
same-era encounter item and its subsequent Results vector would be the minimal
evidence needed before designing a tile change. No additional reward roll is
justified by the empty UI.

## Minimal follow-up and validation limits

For the death gap, the next implementation investigation should feed one of
these exact native death bodies through an authenticated public manager with no
authored scene binding and inspect dispatch, persisted stats and the owned
scoreboard. Verify exactly one count under duplicate delivery and verify that a
retired/wrong-character/wrong-lease source cannot count. A future normal native
mission run should observe one ordinary public-area death, one persisted death
before any restore, and the same count in Results. It need not repeat an entire
campaign rollout.

For Crota's zero kills, a future bounded current-build Finale completion should
compare the stored count, the complete admitted raid F15 vector and the visible
KILLS column. No further loot drop or full-raid claim is required to isolate
that presentation check. Do not mark current native resolution from source
inspection alone.

A temporary read-only `go test -overlay` probe was prepared outside the repo to
decode the two exact death bodies and print public scene roles. Compilation
reached linking, then failed with `ld: write() failed, errno=28 (No space left on
device)`. It did **not** execute and is not reported as a passing test. No
further build attempts were made. Audit conclusions above are from saved images,
independent fixture decoding, source inspection and receipt comparisons.
Temporary probe files are outside the repository at the system temporary
`d1-hud-results-audit-k0bxko3j` directory; no new Go file was written to the
working tree.
