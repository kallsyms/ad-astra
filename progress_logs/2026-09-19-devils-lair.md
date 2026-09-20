# Devils’ Lair continuation — September 19

Resumed after the previous turn paused. RPCS3 PID1018693 and server1020400
remained running on a3950x in d1-tower-pair-2-20260913. T had loaded the
Rocketyard but returned to title for inactivity before any checkpoint test.
Dismissed the inactivity notice and started U through deterministic menu tools.
Server remains fdd2ff8 (complete checkpoint roster plus corrected scoreboard
framing). No health/super helpers were active at resume.

New local trace mirror live-u.jsonl follows the same server trace, preserving
prior T records; tools choose the latest selection/primary connection.

U approach passed128.163s. One guardedZ-100fall atconsole(owner1727759091)
triggered actualdeath. Recovery watch immediately saw barrier/epoch2/deaths1,
then playablecamera4 on its secondpoll. Respawned at162.5296,-254.9507,14.0473
with newowner1627095072. Screenshot shows Hack Mesh Generator inRefinery.
Compact proof: devils-lair-20260918-evidence/refinery-u-recovery.json.
Started bounded600s health1864513/super1864514, then two-hopconsole redeploy.

Continued the recovered instance into stage3d at62kills/4precision/6primary,
with the single deliberate death retained. Real supers plus rifle cleanup
cleared each wave. U3 relocation was rejected before writing under flinch;
U4 readonly observation failed during same-owner component relocation. Tooling
commit6648f46 preserves stderr and retries only explicitly proved AssistReadRace
reads, never controllers;19tests passed. U5/U6 broad sweeps required targeted
cleanup for enemies behind cover. The Wizard died after normal forward3s and
super from J6; its player pose is saved in ignored wizard-u-close-pose.json.
Shank821788700 was killed after rightstrafe2s, target lifecycle disappearance
stopped aim-u-shank2 as expected; server advanced3d at62kills.
Latest bounded600s helpers health1897359/super1897360 (u4), started afteru3
expired. No NPC, mission-state or kill-counter writes were used.

U cleared allthree mesh layers after realcheckpointrecovery at76kills,
4precision,6primary,1deliberatedeath. Lastmajor167477323/80cd05b8 diedfrom
realnorth-inner super; phaseadvancedreach_blast. Compactstate refinery-u-clear.json.
Started10hop exit-u1 withpreserve_view. Helpersu5 health1907262/super1907263,
bounded600s. Walker initialization remainsnextlivecheck.

Exit-u1 all10hops passed142.18s. Normalhallway movement crossed intoBlast16
and advancedwalker/sceneepoch3. Agentcomparison shows selected7Walker effects
byte-identical native8813..9054. Luna persistentthread visually drove south
fromy-234 toy-279 and confirmed namedDevilWalker withyellowhealth, attackfire
and surroundingFallen. Theinitialemptyview wasapproach distance; arena lies
y-320..-350. Lastpose68.89,-279.32,2.45 preserved inluna-u-blast/013-pose.json.
Startedluna-u-walker foractualcombat, sameconversation loweffort. Boundedu6
health1916939/super1916940 active. NoWalker victoryclaimyet.

U Walker proof is recorded in devils-lair-20260918-evidence/walker-u-active.json.
Seven measured outdoor player poses are in the new Blast approach route;
route validation passes but its replay is still untested. Read-only squad3
membership resolved Walker owner1023115550 to entity flags9d020 and resource
definition80ccb8ee. Target lookup now accepts that observed flag while retaining
resource/owner-generation checks; six target tests pass. No alive status is
inferred from that flag. Luna spent the first combat segment too far from the
legs; Gjallarhorn ammunition was consumed without a confirmed kill. The player
then walked to the arena floor and is approaching the platform. Renewed bounded
600s assists as u7: health1923566/super1923567, after stopping only u6 helpers.

U defeated Walker using actual supers and primary fire. The measured near-leg
hop passed16.36s; initial slams were too distant or knocked back. Sprint approach
and four bounded re-aim/approach/slam rounds produced visible damage and a
collapsed wreck. Actual squad clear advanced reach_lair, with stored84kills,
4precision,6primary,1death. The boss death itself did not add an observed
ordinary kill incident; do not invent a statistic from its squad clear. Compact
proof: devils-lair-20260918-evidence/walker-u-clear.json. Bounded assists u8:
health1931123/super1931124,600s after stopping u7.

Luna's first lair survey circled the Walker building and erroneously declared
done on old supporting Fallen. NavMode and server state still proved Blast16.
Static audit then resolved phase05 navpoint63(-2.870086,-375.455811,25.099026)
and door26(-5.032234,-372.566040,24.500002), an elevated west/southwest entry.
Root is navigating normally toward it. The prior sparse late-objective update
omitted field8, while the old Walker marker remained; a scoped typed waypoint
fix is in progress. Neither the marker nor door coordinates are landing poses.

September20 continuation: authored Blastdoor22 at(19.5,-359.4,9.4) matches
U's closed lower shutter; elevated Lairdoor26 is a separate later gate.
Waypoint activation/retirement now projects native-shaped field8 markers with
package-authored positions. Full BAP tests pass remotely on a7950x in15.574s
with required capture/progress fixtures. Local link was avoided due disk pressure.
The first remote attempt lacked fixtures; the second revealed a checkpoint test
still expecting the obsolete21-bit sparse retirement, now replaced with decoded
assertions on allten neutral markers. Waypoint gameplay remains untested until
new server launch. U remains reach_lair/Blast, not a completed strike.

V fresh run begins September20 using6aa3772 server(source includes waypoint and
experimental door22 update), SHA256
8979c228b750c3059a10e2d3d343b0e0fae0dc1d6fe66fdfa55461c974018faf.
Server1950271/emulator1950293 on samea3950x container; bothLLVM confirmed.
Full BAP tests passed15.468s after correcting scene lookup to authored hash
(e54193d4, not human name blast). U DB backed up remotely before restart.
Door candidate is not live-verified yet. Seven completed U combat output dirs
were SHA256-verified onto remote mac-combat-u-archive before local removal;
manifest remains in ignored archived-combat-u.json. No primary evidence deleted.
