# HUD presentation audit

October 15, 2026. This compares retail references, native screenshots, their
receipts and current source. The initial audit used historical evidence; targeted
follow-up checks are explicitly identified below. Historical screenshots qualify
their recorded builds. Mission completion does not establish HUD parity.

## Findings

| Area | Intended presentation and observed result | Assessment |
| --- | --- | --- |
| Shadow Call countdown | Retail shows teal M:SS beside the collapsed objective diamond. Our corrected screenshots show 3:46 then 3:28 in that location. | Visibility, placement and decrement accepted. Exact second-boundary formatting remains unqualified. |
| Patrol Warsat countdown and participant count | Corrected Moon screenshots show the countdown and Guardians Linked changing 0→1→0→1 during ordinary crossings. | Accepted for the tested solo site. Counts above one and other sites have source coverage, not equivalent visual acceptance. |
| Patrol Warsat capture percentage | Historical screenshots showed native progress leading the independent server clock. The repair holds native capture at zero until Ghost, then follows qualified native feedback and requires the native ownership terminal for success. | Targeted solo Moon reset, ordinary pause/resume, terminal and Orbit exit accepted. Server percentage uses the recovered coarse scalar codec; it is an estimate of the exact native ring value. Exact partial-progress restoration into a recreated entity remains unrecovered. |
| Fallen S.A.B.E.R. Warsat | Retail shows Defend the Warsat with a countdown, and capture at 100% while 0:53 remains before advancing to Open the Bunker. The first repair rendered a running/pausing clock but selected unrelated decryption text. The corrected source selects the installed private objective and uses native capture ownership transfer for success. | Corrected heading, countdown, pre-Ghost reset and ordinary pause/resume are accepted natively. The completion probe hit the reconstructed maximum at roughly 24–25 FPS; a second host remained at 19–20 FPS before combat, so live capture-terminal-to-bunker acceptance remains open. An offline integration test adapts only the address of accepted same-receiver capture feedback and verifies the real handler, persisted shore-scan phase and outgoing objective retirement/activation. Capture completion and maximum countdown are independent. The existing 205-second occupied maximum and recoverable retry remain explicitly reconstructed; exact retail initial limit, empty-ring pause and failure behavior are unqualified. |
| Last Rites survival | Retail shows Stay Alive without a numeric countdown, then naturally hides the heading. A targeted earned-state restoration entry now shows STAY ALIVE at 4–5 seconds and natural hiding at 28–29 seconds. | Accepted for the source-equivalent restoration-entry path, followed by ordinary Orbit exit. No production change needed. This is not a fresh coffin transition or a whole-current-build pass. |
| Wolves' Gambit Oracles | The repaired producer uses the installed Destroy the Oracles objective and Completed/Required counters. An earned-entry native check shows 0 of 6, then 1 of 6 after a real Oracle kill, followed by the natural round reset. | Heading and count accepted, with ordinary Orbit exit. The mode-1 widget has a count-change animation; an immediate screenshot can still show the prior count. No numeric round clock was added. Marker parity and all-six scheduling remain separate evidence boundaries. |
| Black Garden and Garden's Spire statistics | Historical Results omitted owned public-area deaths. The repaired shared ingress counts ambient observations once while retaining separately admitted mission death effects. | A genuine Garden's Spire Barrens death persisted one and published F15 death slots 20/22 as one about 4 ms later; real respawn and movement retained it. Both historical native fixtures and duplicate/retry/admission cases pass offline. No new full-mission Results replay is claimed. |
| Crota statistics | Historical Results showed Kills 0 against a durable total of 18. Normal1752 now projects common Kills into Crota's installed descriptor1, rather than the default23-slot layout. | A disclosed HUD-only Kills8 fixture through the real projector shows8 in both Activity Rewards and Crota Mission Summary, with native authority/display-model and whole-F15 joins. This validates the bounded layout repair, not eight earned kills, raid completion or rewards. See the [native result](../progress_logs/2026-10-26-visual-semantics/presentation/P05-crota-scoreboard-native-result1842.json). |
| Crota reward tiles | Results has two empty reward placeholders; Swordbreaker is visibly present in inventory and the receipt records it plus two Radiant Shards. Encounter rewards are separate from the mission-complete item vector. | Inventory delivery is proven. A retail requirement to repeat those encounter drops in the Results tiles is not established; empty tiles alone are not a confirmed parity defect. |
| Other countdown families | Saved Cerberus evidence shows Mission End / Seconds remaining: 27; Council shows Liturgy of Ruin 0:02 followed by the attributed death. | Both have visible evidence through their own mechanisms. Neither establishes F32 objective-timer behavior. |

An October 28 isolated Restoration check holds a disclosed positive, paused F17
timer while changing only F16 Phase3→6→3. Phase6 shows the Mission Complete /
Restoration banner and Mission End / Seconds remaining: 30; returning to 3 removes
those displays and retains responsive play. [Root review 189](../progress_logs/2026-10-26-visual-semantics/environment/countdown6-accepted-002.json)
accepts that scoped Countdown6 presentation. This does not independently verify
timer fields, countdown duration, earned completion or rewards. The actual long
dwell, renderer corruption and ordinary cleanup reset-bit difference remain in
the receipt; no pixel-perfect HUD restoration is claimed.

An October 28 solo Lair check links the F34 hard-wipe timer to the Guardian Down /
Waiting to Revive countdown. In the disclosed non-aging display fixture,
changing only RemainingTicks 20→10 changes 0:02→0:01.
[Root review 191](../progress_logs/2026-10-26-visual-semantics/presentation/P03-wipe-timer-root-independent-review003.json)
accepts this scoped forward effect. Native authority and cache restore 20/2,
but the restoration original is black, so visual reversal remains unverified.
The copied 30-second reset policy and Running=true/Rate=0 preparation are fixture
controls; independent Rate/Running behavior, retail reset duration and personal
or cooperative respawn rules remain separate.

The object timer has a separate metadata accessor. Native00c830a0 requires both
ObjectTimer Enabled and argument+20 (`Unknown20`), then returns configuration
metadata through interface808022e1; it does not directly return seconds. The
known F32 progress callback is a different interface/method. The
[bounded source check](../progress_logs/2026-10-26-visual-semantics/presentation/P02-object-timer-presentation-source002.json)
has no joined timer-bearing widget. A distinct visible gameplay effect would
also qualify this recipient; digits are not required. The
[gameplay-scope follow-up](../progress_logs/2026-10-26-visual-semantics/presentation/P02-object-timer-gameplay-scope003.json)
finds an authored timer-value expiry branch, but its visible action remains
unjoined, while the server impact deadline independently removes the object and
attaches the damage holder. `Timer` forwards the shared core unchanged to this
distinct recipient; it does not add seven new scalar meanings or establish an
object-specific visual effect through the accepted HUD examples.

The personal unrestricted respawn countdown has a separate keyed input.
[Root review 207](../progress_logs/2026-10-26-visual-semantics/environment/personal-respawn-cold-accepted-013.json)
qualifies cold normal-key `1f8692de` Real3 versus7: native counters start at
90 versus210 ticks at30Hz, and original Guardian Down images show IN2/IN6 and
then ready. Screenshots and native samples are asynchronous; they do not measure
exact wall-clock duration. A2 restores native3 without another death, so visual
reversal is unverified. Other Real keys, hot application and F34/co-op/Darkness
behavior are not promoted by this recipient-specific result.

An October28 Moon fallback check changes only waypoint Position.X by +4 and
restores it. The selected shield marker moves center → left → center after
source-valid absent-target preparation. [Root209](../progress_logs/2026-10-26-visual-semantics/presentation/P01-position-root-independent-review017r3.json)
accepts this X-only effect. Source/candidate XYZ and selected/UI XY are joined;
selected/UI Z+0 remains an observed fixture guard, with no Z interpretation.
Body pose and commanded angles hold, but actual camera animation reaches about
1.02° A-to-B and the banner/Ghost/countdown animate. The result does not claim
exact-camera or whole-screen equality, Y/Z control, general units or safe floors.

The scoreboard's `ConfigurationKey` (legacy JSON `DefinitionHash`) selects a
configuration within the selected definition. Native003a3e94 reads authority+445c and matches
the definition's keyed configuration rows; native+4470 holds the separately
selected asset. The reviewed package definition80aa3d87 has only key811c9dc5,
so another definition asset is not a legal alternate key for that recipient.
The [source check](../progress_logs/2026-10-26-visual-semantics/presentation/P05-definition-namespace-source003.json)
adds no visual result or statistics11/20 coverage.
The [root338 retained association](../progress_logs/2026-10-26-visual-semantics/presentation/P22-DefinitionHash-default-config-observation001.json)
qualifies only default key811c9dc5 selecting the visible Kills, Precision Kills
and Deaths columns. Actual native header/23 descriptors and complete packet
values are retained; live configuration-row bytes were not sampled. No alternate
key treatment, asset substitution or broader numerical domain is established.

An October 31 private cold-entry check joins the authored Anomaly128/Clash95
configuration to Results panels Alpha and Bravo for native Team IDs16 and17.
The [whole wire/native and original-frame comparison](../progress_logs/2026-10-26-visual-semantics/presentation/P15-Team013-result001.json)
supports observational `ActivityScoreboard.Teams` and `ActivityScoreboardTeam.Team`.
Changing only the first team statistic1200→600→1200 changes Alpha's displayed
Score in the same order, with ordinary ticks advancing and the same3→7 rearm
between legs. That first Score slot has causal acceptance; other team-statistic
slots remain untested. The disclosed Restoration entry supplies this synthetic
display fixture; the winning banner establishes no earned win, completion or
rewards. The native+43d4 float vector remains separately unclassified;
`Totals` is retained only as its legacy JSON key.

The private Anomaly128/Salvage96 fixture qualifies `ActivityScoreboardEntry.Team`
for one matching authored entry with character0 and actual local Team16.
Changing only Team16→17→16 changes the blue “Salvage Bonus!” banner to red
“Enemy has Salvage Bonus!” and back; empty-vector cleanup removes it.
[Root331's complete wire/native comparison and originals](../progress_logs/2026-10-26-visual-semantics/presentation/P17-Entry-Team-result002.json)
retain ordinary clock progression and the synthetic admission limits. The
first failed attempt exposed an independently confirmed raw32 codec bias bug;
its wire/native failure and cleanup remain preserved. The authored lookup key
is now named `DefinitionKey`, with legacy JSON `Unknown00` and frozen audit IDs
retained. No neutral, character-bearing or other entry definition is qualified.

Retained solo Restoration Results also qualify
`ActivityScoreboardPlayer.CharacterKey` observationally. Its raw64 value matches
the actual admitted character and is copied into the local Results row before
the native metadata lookup. The [exact source and original-row join](../progress_logs/2026-10-26-visual-semantics/presentation/P19-Results-CharacterKey-retained-observation001.json)
does not test an alternate key or qualify the separate name, class, level or
Light producers.

The Results reward `missionRewardItem.State` has a scoped observed snapshot
association: its complete embedded item body matches the admitted owned Weapon
Parts item and remains held during the outer Quantity2→3→2 display contrast.
The [native snapshot export](../progress_logs/2026-10-26-visual-semantics/presentation/P21-Results-reward-State-retained-observation001.json)
reads this full State separately from outer Kind and Quantity. Root336 accepts
that carrier role; the held State is not proven to cause a particular pixel,
and the optional State-output call was not sampled. No child-property or
Kind-alias acceptance follows.

An October 29 Last Array check associates F35 `LootSensorState.Enabled` with
the authored physical Ghost producer. Enabled=true accompanied a real source
kill and ordinary walking pickup; after a sole false publication, a second
original-cohort kill produced no new Ghost marker in the timed stills. Normal
bubble exit/reentry restored true, and a replacement-cohort kill produced a
second walking pickup. [Root234](../progress_logs/2026-10-26-visual-semantics/actors/loot-enabled-root-independent-review002.json)
accepts this as observational only: the B victim's direct eligibility pair was
not sampled, the private restore refused changing sensed player adjustments,
and ordinary reentry replaced the cohort. It is not isolated causal disablement
or a same-cohort reversal. The 30-second clip lacks absolute start/end timing;
the later no-marker still is independently bracketed about 50 seconds after
the B kill. Both genuine pickup serials and the stopped/restored closure are
preserved; inventory grants, drop probability and sibling fields stay separate.


An October 29 earned Last Array finish check verifies `TriggerInitialState.Enabled`
under the ordinary paired arm contract: false/tick0 at qualified owned F58 contact
held the readable Return to Ghost objective without completion; true with fresh
stamp6132 produced owned native2665, Mission End and Activity Rewards.
[Root236](../progress_logs/2026-10-26-visual-semantics/actors/trigger-enabled-root-independent-review001.json)
accepts Enabled as a member of that joint input contract. It does not establish
isolated Boolean sufficiency or independent ActivationTick units or scheduling.
Native last-report latch6133 then coexists with the ordinary false/tick0 disarm.
The preserved earned continuation, precontact false interception and guarded
console-floor approach are disclosed preparation. This terminal forward check
does not claim a full mission playthrough, visual reversal or return to Orbit.

An October 30 check qualifies `PlayerObjectiveState.ObjectiveCount`
observationally in the authored Category1 Moon Warsat HUD: actual Count1
accompanied **BRONZE TIER**. Its exact local table maps 0 to empty, 1 to Bronze,
2 to Silver and 3 to Gold; 0/2/3 remain source-only values.
[Root250](../progress_logs/2026-10-26-visual-semantics/presentation/objective-count-tier-root-review007.json)
retains the full native/wire 1→3→1 sequence and exact Count0 cleanup, but B/A2
showed no tier label, so there is no visible A/B/A pass. The authored one-off
animation triggers only on increases, making 3→1 an insensitive retrigger
control. Missing B/Gold, the unsampled widget +184 latch and other category
consumers remain separate limits; the generic field name is retained.

An October 31 follow-up qualifies the `NewUserExperienceState.Entries`
start/display path observationally. A post-editor queue-clear/abort control
showed no Sparrow prompt; a fresh lifetime with one appended typed start
request displayed the exact authored **Sparrow Training** title and Nav Mode
instruction. Complete native and wire records join the requested sequence to
the visible prompt. The [root267 evidence](../progress_logs/2026-10-26-visual-semantics/presentation/P13-entries-visible007-proposal.json)
discloses the separate lifetimes, ordinary setup and clock/lighting cofactors.
The [root269 selector contrast](../progress_logs/2026-10-26-visual-semantics/presentation/P13-definition-hash-visible010-proposal.json)
also qualifies `NewUserExperienceEntry.DefinitionHash` observationally: changing
only that public ID selects **Sparrow Training** versus **Now in Nav Mode**.
All other 712-byte authority storage and companion values are held. The caption
does not establish actual Nav Mode or Sparrow state. Other commands, remaining
child fields and enum meanings remain separate.

Root275 reuses those exact records for `NewUserExperienceEntry.Unknown00`
only as the [start1 command-selector role](../progress_logs/2026-10-26-visual-semantics/presentation/P13-command-start-existing-reuse001-proposal.json).
All six B/C wire records and both coherent native authorities retain that
value, with the resolved authored sequence and visible prompt. This adds no
experiment, opcode-only causal contrast, other opcode, enum or field rename.

The [root260 inconclusive trial](../progress_logs/2026-10-26-visual-semantics/presentation/P13-explicit-start003-result.json)
and later insensitive Your Subclass controls remain preserved. Its first-row
flag can suppress that entire sequence; clearing the flag also allows an
automatic prompt without an F39 start request. Command7 clears the queue while
preserving the active sequence, and command4 aborts the current sequence. Their
names remain source-only; the accepted visible witness uses the distinct,
source-qualified Sparrow sequence.

## Evidence and remaining checks

Root272 qualifies the exact Crota `shieldVitality` feedback observationally:
ordinary aimed shots shorten the white shield overlay over a held full yellow
body bar, then both native shield and visible white width recover. The same
bound actor reports Shield1→0.889847517→1 and four-bit field9 codes14→13→15;
all83 full native samples retain Body1. The [bounded result](../progress_logs/2026-10-26-visual-semantics/actors/crota-shield-visible001-proposal.json)
discloses the synthetic checkpoint,700Attack fixture and player-only assists.
This covers partial depletion/recovery, with bracketed video/native timing;
shield-zero, stun, capacity, immunity, balance and other entities remain open.
Earlier inconclusive views and setup refusals remain preserved.

Detailed references, screenshot observations, source locations and evidence
limits are recorded separately:

- [Shared HUD and Warsat audit](../progress_logs/2026-10-15-hud-audit-shared.md).
- [Warsat progress follow-up](../captures/rpcs3/analysis/20261015-warsat-progress/native-progress-positive.json).
- [Fallen S.A.B.E.R. initial audit](../progress_logs/2026-10-15-hud-audit-saber.md).
- [S.A.B.E.R. capture/deadline contract](../progress_logs/2026-10-15-saber-capture-deadline-contract.md).
- [S.A.B.E.R. targeted native work](../progress_logs/2026-10-15-saber-hud-native.md).
- [Corrected HUD and timeout evidence](../captures/rpcs3/analysis/20261015-saber-hud-fix/candidate7-epyc-timeout/native-timeout-negative.json).
- [Faster-host performance boundary and teardown](../captures/rpcs3/analysis/20261015-saber-hud-fix/candidate7-a795-performance/native-performance-negative.json).
- [Last Rites and Wolves' Gambit audit](../progress_logs/2026-10-15-hud-audit-story-timers.md).
- [Wolves targeted follow-up](../captures/rpcs3/analysis/20261015-mission-hud-fixes/wolves/receipt.json).
- [Last Rites targeted follow-up](../captures/rpcs3/analysis/20261015-last-rites-heading/receipt.json).
- [Crota and story Results audit](../progress_logs/2026-10-15-hud-audit-results.md).
- [Public-area death follow-up](../captures/rpcs3/analysis/20261015-mission-death-accounting/native-receipt.json).

For progress-source work, compare the qualified native receiver fraction,
visible percentage and server completion progress at the same time, including
an ordinary exit/reentry. A correct participant count does not qualify progress
rate or completion timing. For statistics, trace the original owned death and
the exact stat ID consumed by each Results column before changing rendering.
For Oracle objectives, qualify text, count updates and markers independently.

`ObjectTimerArgument.Timer` has a scoped observational carrier role in the
retained Crota attack: its completed embedded core reaches the registered timer
receiver and is the held prerequisite for the observed expiry-linked whiteout.
The parent was held across the Enabled comparison, so this does not establish
parent or scalar pixel causality, F17 semantics, or generic timer units. The
fresh P23 counterfactual remains pending; its setup failures are preserved and
owned runtime is closed. See the [root344 proposal and limits](../progress_logs/2026-10-26-visual-semantics/presentation/P23-Timer-parent-retained015-role-proposal006.json).

Remaining unnamed F32 fields, exact timer rounding, and unsupported timer
families are research or coverage limits, not demonstrated visual bugs. Use the
existing accepted gameplay as the starting point for short targeted checks;
there is no need to replay entire missions to inspect a label or timer.

Future visual acceptance should record the objective state, screenshot time,
server state, expected text/value and retail reference together. Inspect the
actual image: several files called countdown or survival contain Results or
respawn screens. Dismiss unrelated tutorial overlays where possible, and do
not confuse a naturally collapsed objective banner with a missing producer.

Root346 qualifies `missionTimerState.ActivityTimerState` as the family17 timing-snapshot carrier in the retained Restoration Mission End30 observation. The exact authored lifetime reference selects common timer17:2, and its native remaining-seconds path feeds UI data. The timer was held; no timer-only causality, scalar timing result, final widget-instance binding or direct guest-cache read is inherited. See `progress_logs/2026-10-26-visual-semantics/presentation/P24-F17-parent-retained189-role-proposal024.json`.

Root347 reconciles `PlayerObjectiveState.Phase` with the existing root8 causal3→0→3 objective-panel contrast:3 shows the title, description and icon,0 hides them, and3 restores them in Restoration NavMode. The prior open parent assessment remains history. Other numerical states and broader lifecycle meanings remain unlabelled; this does not establish F16 or cinematic phase semantics.
