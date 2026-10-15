---
name: implement-destiny-missions
description: Implement, extend, or finish Destiny 1 story missions, strikes, raids, quests, encounters, patrols, and public events in this server. Coordinate parallel implementation workers, reconstruct retail mechanics from guides and installed packages, complete an offline implementation, then run targeted RPCS3 gameplay validation. Use for requests such as implement these missions, add this quest, finish this raid, or implement and verify an activity.
---

# Implement Destiny missions

Keep the main agent on coordination, shared integration, review, and validation
tracking. Dispatch implementation to workers with explicit ownership. Finish the
initial activity or quest implementation offline before starting gameplay trials;
then use native play to resolve the remaining physical and protocol boundaries.

## Establish the working agreement once

Read the conversation and retained coordination ledger before asking anything.
On resumed work, reuse qualified source artifacts and accepted gameplay rather
than restarting research, implementation or validation from scratch.
On the first use without an existing host agreement, ask which machines may be
used for implementation/builds and GPU validation, offering **only the machine
the agent is running on** as an alternative. Continue guide/package research
while awaiting that answer; do not start remote trials on unapproved hosts.

Reuse the agreed list for subsequent requests and resumed turns in the same
workstream. Record it in the coordination handoff, with any later availability
changes. Check reachability and resources before a trial; ask again only when
the list is missing, the user changes it, or an unavailable host requires a new
choice. This skill supplies no hostnames, paths to other people's installations,
credentials, or implicit permission to use an additional machine.

Also retain the agreed character/accounts, assists, variant scope, and recovery
permissions. Do not ask again for an already authorized earned-snapshot restart.
An unlocked starting character is a disclosed fixture, not evidence that its
prerequisite quests have been earned. Keep access secrets out of prompts/logs.

## Dispatch and coordinate

- Use Sol 6.1 with xhigh reasoning when available, unless the user selected a
  different model. Honor actual model/tool availability. Give workers the
  relevant context, current findings and exact evidence paths; an isolated
  context fork needs a self-contained handoff.
- Assign one active activity to each gameplay worker. Queue another only after
  the current acceptance boundary closes. A quest's shared inventory/vendor
  rules and its public events can have separate implementation owners; coordinate
  those interfaces before editing shared code.
- Maintain a compact ledger: task, owner, files/interfaces, source revision,
  static checks, remaining native boundary, host/trial/profile/RPCN identity,
  current experiment, evidence, blockers and next action. Share newly decoded
  schemas, identifiers and lifecycle rules with all affected workers promptly.
- Reserve a distinct disposable DB, server/ports, emulator profile, RPCN account
  and evidence directory per independent trial. Multiple clients in a deliberate
  multiplayer test share its server, with one controller owner per emulator.
  Co-located workers must know about each other. Stop only owned processes.
- Keep each implementer responsible through fixes and verification. A dedicated
  dynamic worker receives the completed static contract and implementation,
  rather than rediscovering them. The main agent does not take a competing
  implementation lane; it handles shared build/test coordination and review.
- Poll on a roughly three-to-five-minute cadence during long runs, using pushed
  milestones sooner. Report new evidence or blockers, not repeated activity
  summaries. Retry/prod transient model-capacity failures; repeated explicit
  rate-limit/429 failures can justify pausing the newest worker.

Use [the worker prompt](references/worker-prompt.md) for every implementation
handoff, filling in concrete scope and ownership rather than pasting an entire
conversation. Do not start more live trials than the agreed hosts and available
accounts can support.

## Read the existing model before researching again

From the repository root, read `AGENTS.md` and its required current notes, then:

- `notes/static-encounter-reconstruction.md` and
  `notes/encounter-native-semantics.md` for package graphs and native semantics.
- The relevant activity, checkpoint, quest/investment and protocol notes.
- `notes/rpcs3-world-driving.md`, the sibling
  [rpcs3-control skill](../rpcs3-control/SKILL.md), and current helper usage in
  `tools/README.md` before any emulator work.
- `progress_logs/2026-10-10-strike-rollout-retrospective.md`, including its story
  follow-ups, for the concrete failures behind the checks below. Read individual
  run logs only when they supply a needed evidence boundary.

Do not treat a proposed tool in the retrospective as already implemented. Prefer
extending the existing exporters, lifecycle fixtures and guarded controls over
creating parallel implementations.

## Complete the initial version offline

1. **Establish intended gameplay.** Web-search guides, walkthroughs, tutorials,
   wikis and relevant video segments for the installed game version. Record the
   start/unlock conditions, objective order, mandatory enemies, damage gates,
   interactions, travel, timers, failure/retry, rewards, NPC hand-ins and successor
   quests. Separate optional content and difficulty variants. Compare conflicting
   sources; a guide supplies mechanics, not wire fields or numeric identities.
2. **Resolve installed identities.** Verify manifest-selected package revisions
   and compressed blocks before extraction. Join Director node/activity hashes,
   scenario/state, scene entries, registries and placements. Use the existing
   sensor catalog, encounter graph, trigger-volume and candidate exporters;
   follow typed unresolved dependencies, including directly declared globals.
   Do not infer a missing resource from a zero-filled or unregistered extract.
3. **Build a source contract.** Extract scoped sensor IDs/families, objectives,
   squad categories and alternatives, AI selectors/policy rows/firing areas,
   fixed actors, filters, triggers, monitors, doors and spawn placements. Follow
   component inheritance and placement overrides, expression/pattern bindings
   and native consumers when needed. Record source hashes/offsets and distinguish
   extracted facts, recovered semantics, reconstruction policy and unknowns.
4. **Plan state and travel.** Write the complete objective/phase graph, including
   prerequisites for each gate and every retry path. Check for circular gates,
   unreachable required enemies, premature triggers and timer soft locks.
   Derive a candidate route from actual bubble connections and authored spawns,
   objectives/volumes and terrain support. Record map ownership and coordinate
   transforms; a marker, enemy, bounding-box top or firing area is not safe floor.
5. **Implement the whole requested flow.** Reuse shared mission definitions,
   population, checkpoint, serialization, inventory and reward helpers. Represent
   wire data with typed structures and state-derived generators. Preserve
   qualified unknown fields; avoid capture replay, raw payload literals,
   one-trial special cases and development flags. Connect actual quest credit,
   unlock/vendor availability and once-only rewards as well as the final boss.
6. **Run meaningful static checks.** Exercise the actual adapters with independent
   source/capture fixtures and valid negative controls. Test semantic equality
   and relevant invariants; serial counters and other incidental bytes need not
   match a capture. Verify that selected tests and control cohorts actually ran.
   Give the coordinator the complete initial implementation, check results and a
   short list of facts that still require native observation before launching.

Important preflight cases from the retrospective:

- Cold first enable and constructor dependencies; actual main selection,
  leased C03, refresh/heartbeat order, Current, Ready-only, Started and playback
  retirement. A conveniently pre-initialized test does not cover admission.
- F1 desired population versus allocated members; candidate alternatives are not
  counts. F2 fixed-actor lifetimes and F35 pickup producers require their own
  witnesses. Allocation, visibility, damage, death and quota exhaustion are
  separate facts. Do not broaden player kill credit to arbitrary destruction.
- Fresh generations/seeds, sparse updates, duplicates, stale reports, leave/EOF,
  reentry and wipe/reset. A zero getter without a qualified current-life terminal
  must not complete an encounter. A boss kill is not a synthetic pickup.
- Physical gates and traversal producers as well as combat: exact controller
  family/channel, alias placement/group, initial State, player-token merges,
  Ghost highlight/proximity versus held Deploy/Hack, and earned-stage triggers.
  Door names, delivered commands and equal XYZ do not prove passage or aliases.
- Old-scene publication after a crossing, failed/partial writes and frozen retry,
  actual serving projector, native publication-clock sampling, reconnect timers,
  checkpoint spawn and restored objective/gate state. For paired devices require
  each one's own current-revision endpoint acknowledgement.
- Consistent registered activity identity through completion and rewards;
  original-event eligibility, duplicate/reordered delivery, inventory retirement,
  quest progression, pending award retry and automatic successor activation.

## Validate only the unresolved native boundaries

Use the custom RPCS3 build and the standard control skill, with LLVM PPU/SPU.
Verify the complete trial binding—binary, DB, mounts, network redirection,
profile, account and revision—before launching. Preflight helper CLI arguments,
output types and unique artifact paths offline, before spending a timed window.

Start with deterministic title/character/Director scripts. **Use guarded
teleports for qualified travel as soon as possible.** Use static map inspection
or one short visual exploration to qualify landings, then save and reuse a
deterministic route. Do not repeatedly walk or ask a vision model to navigate an
already known corridor. Cross trigger volumes and load boundaries with ordinary
input; a hop into a foreign unloaded bubble is not a valid transition test.
Re-resolve owned player/physics identity after loading or respawn, await helpers,
and never bypass a failed guard or blindly retry an uncertain write.

For genuinely unknown visual navigation, use the existing Luna driver in fast
mode with low reasoning, one continuous conversation per game session and only
bounded screenshot/controller access. The supervising worker owns code, traces,
processes and assists. Measure camera pose; use point-minus-current for direction
APIs and restore a useful ground view before interpreting an obstacle.

Apply authorized health/ammo/super and other supported assists with bounded
lifetimes and write journals. Where explicitly authorized, enemy-health
preconditioning must leave a valid positive current lifetime and require the
actual remaining attack/terminal; never count a written counter, sensor or
completion flag as gameplay. Disclose the assistance and retain its limits.

At each new mechanic check the visible world **and** original server traffic and
persisted state. Test first allocation/interaction/hit early, before replaying a
long route. Distinguish equipment, blocker pose, target lifetime, hit and terminal;
change one variable per comparison. Stop repeating an unchanged failed angle or
route: retain one useful negative, identify the next falsifiable boundary and
adjust the hypothesis or perform targeted RE. Rendering and PINE “running” are
not liveness: require real input response and gameplay traffic, maintain digital
and analog activity, and track auth/assist deadlines without changing production
timeouts to conceal a stall.

Preserve already accepted gameplay. After a fix, use static regressions and a
targeted native spot check of the changed boundary. Use an authorized exact-earned
snapshot continuation when appropriate, with fresh connections and cleared
transient observations; record its provenance and verify unchanged earned state,
stats/rewards and unrelated tables. This is a test recovery technique, not proof
of ordinary persistent checkpoint parity. Do not ask to reapprove an existing
session-wide recovery authorization.

Unless the user asks otherwise, validate the main Director activity dynamically;
wire supported variants and check their policy differences statically. Do not
turn each difficulty into another full live run by default.

## Close the requested acceptance boundary

A worker is done only when the scoped end state is established: required enemies
and interactions, settled bubble transitions, final native terminal, Results,
once-only rewards, actual inventory item, quest advancement/unlocks and the
requested orbit exit or automatic next destination. Check multiplayer sharing
when it is requested or when the change affects that behavior. A driver's “done,”
empty room, successfully sent command or saved completed snapshot alone is not
acceptance. Separate genuine remaining failures from unrequested optional parity.

Workers return concise evidence with revision/fixture/assists, accepted boundaries,
remaining limits, reusable routes and owned teardown. Keep bulk media and private
restoration tools ignored; never introduce executable Go packages under captures.
The coordinator reviews shared interfaces and runs the applicable repository
checks on the coherent final tree. Follow the user's commit/push scope and
`AGENTS.md` pre-push requirements; do not treat a push as passing CI.

Update current notes with settled findings, append chronological progress logs,
and add reusable tooling usage to `tools/README.md`. Finish with a compact
retrospective: which initial static assumptions failed, which checks could have
caught them, and which dynamic mistakes should change future worker prompts.
