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

V2 server1955421 now uses1136cea source, binarySHA256
415020e6d51c44e918d80f2201bbed432bcb2d3ae52ec2bcbaabd92dc462d989.
It adds ready-entry Lairdoor26 opening and retains native reset framing;
full BAP passed15.366s. Same emulator1950293 reconnected after the intentional
server restart (expected weasel), normal content verification then character select.
Both door effects remain pending gameplay proof.

V2 approach passed126.13s; newinstance devils-lair-14c4ecbde1822180212799205b0e9a3f,
playerowner922451968. Initial replay rejected a stale local trace mirror before
movement; fresh live-v2.jsonl fixed that. Ordinary Ghost deployment started1a.
Fixed sweep stalled at8kills; read-only member hints led back to the measured
console and cleared1a. East/central measured hops cleared layer1 at23kills.
Opt-in --squad-hints now ranks only existing measured poses;36offline tests pass.
Its first live attempt failed before movement because Remote.command specified
timeout twice; facb4fb fixes that with a wrapper regression test. Subsequent
ranked combat reached layer3 at47kills/0deaths. Bounded v3 helpers are1976811/
1976812, renewed after v2 helpers, no NPC health or mission-state writes.

V2 reached3e at76kills/1primary/0deaths, then the retail client returned to
Orbit with "STILL THERE? ... inactive." The measured combat sweeps' repeated
super chord did not keep the session active; aimed rifle fire killed the final
3c Shank and advanced3d but did not prevent the later timeout. Supervisor
stopped on nonplayable camera. This is not a Blast/checkpoint success.
V3 super helper had stopped safely on disagreeing player references; bounded
v4 helpers1987184/1987185 replaced it before3d. Completed V1..V3 combat artifacts
were SHA256-verified to remote mac-combat-v-archive before local removal.
Actor field8 live-binding evidence is now tracked in
2026-09-20-actor-field8-live-binding.md: default category0 body vitality, separate
from shields; boss-specific override and retail reinforcement thresholds remain
unverified. W uses the same server, relaunching normally from Orbit.
After V2 idle return, Orbit cursor movement worked but Cross on centered Launch,
Circle and Start did not. Explicit connected-neutral1s/Cross.5s/neutral3s also
failed; no launch request appeared. Restarted only owned emulator1950293 with
standard rpcs3ctl stop/start; W emulator1993077, same server1955421. Normal
menu automation is being rerun. New generated combat hop recipe (52fc9e8) uses
Square reload plus one brief forward super; inactivity prevention not yet proven.
Static input audit found no digital-only overlay suppression. Existing gameplay
stage36 RE selects MIN(last digital-change time,last analog-change time) at
8b3b04..24, explaining inactivity during stationary supers/rifle and memory hops.
This supports the revised forward-input recipe; the separate post-Orbit button
failure has no proven cause. W deterministic character-select cursor initially
landed left of the card; root nudged onto the visible Log In hover before Cross.

W clean boot1993077 restored normal buttons/character level40 and ship after login.
Two destination-revealed cards were dismissed. Normal strike matchmaking then
created devils-lair-868884bb425831f1764acc31f381a889; playerowner33259527.
Bounded w1 health1998564/super1998565 started. First approach invocation used
plain python and failed before movement because Pillow was missing; uv replay
then reached the Refinery console. No server changes relative to V2.
W approach passed129.94s. Revised combat cleared opening groups and all but one
Shank using real supers. Root stopped w1 supervisor, resolved final gate member
1408991298/80cd0482 read-only, then aimed rifle fire killed it: layer1 cleared at
23kills/1primary/0deaths. Aim stopped on target lifecycle change, expected after
the kill; no retry. W2 bounded600s helpers2008238/2008239 replaced stopped w1
helpers. Combat continues through layer2; full inactivity fix still unproven.
W reached3e at73kills/2primary/0deaths after normal combat. Wizard cleanup used
measured west-j6 and real super, then aimed rifle fire on fallen owner50036992;
3a advanced3b at51kills. Bounded w3 helpers2018331/2018332 replaced w2. Current
loop w4 targets only final stage's actual gate squad. Isolated candidate commit
da5500f on mission-runtime worktree adds optional typed squad routing fields and
Sepiks boss(3,6); reviewed but NOT integrated/installed pending baseline behavior.
Its focused Go tests passed in independent a7950x /dev/shm workspace.
W mesh encounter cleared at83kills/2primary/0precision/0deaths. Final gate enemy
1056669729/80cd0142 moved behind central machinery; fresh-snapshot primary aim
and an east-floor slam did not clear it. Real Triangle hold selected Gjallarhorn,
Square loaded earned reserve ammo, then a real aimed rocket cleared the gate
(and another enemy). State advanced reach_blast without injected counters or
NPC writes. W4 helpers2030332/2030333 replaced w3 after guarded health stop.
Revised reload/forward-super input survived the complete encounter without idle
return. Started tracked ten-hop view-preserving exit-w1.
W ten-hop exit passed137.77s. Timed ordinary corridor input needed two additional
stair/beam adjustments due frame-rate drift; normal movement admitted Blast at
(95.7681,-203.5585,9.4159), sceneepoch2. All seven Walker command gates completed.
From outdoor entry(95.8128,-219.4609,9.4430), a single guarded player Z=-100 poke
triggered a real death. Checkpoint restored Blast epoch3/first-person gameplay,
83kills/2primary/0precision retained, deaths1, with Cut Through the Fallen HUD.
No counter/sensor/mission-state writes used. W4 assists were already defunct;
new ownership needs fresh bounded assists. Detailed receipts remain ignored
blast-w-fall.json and blast-w-recovery/events.json pending compact proof.

W compact checkpoint receipt is now preserved in
`progress_logs/devils-lair-20260918-evidence/blast-w-recovery.json`.
The seven-hop Blast approach replay passed83.17s, and the near-Walker combat
landing passed16.21s. Subsequent real slams raised kills83→89; Walker still
present. Post-checkpoint sq_tank reports state3, so the existing state4-only
non-Refinery presence gate needs examination before checkpoint completion can
be claimed. Bounded w6 health2045374/super2045375 replaced stopped w5 helpers.
Walker field8 optional authored override is nonempty8dc9d5f7; the default body
vitality getter formula must not be assumed for this actor. See
`progress_logs/2026-09-20-walker-field8-binding.md`.

W later naturally reported sq_tank4 at sequence29 during combat; earlier3 is
not proof of permanent blocking. Commit271ff16 adds a separately tested narrow
population-backed3 witness; it is NOT installed in this run. Root validation
initially lacked the existing refinery-population-witness fixture in the RAM
workspace; after copying that fixture all TestDevilsLair tests passed0.430s.
Four actual rockets were consumed; Walker remained visibly alive. w6 super
helper stopped safely on a moving component, then fresh w7 helper2049945 was
started. w8 health2053062 replaced w6. Reused continuous Luna low session for
visual combat. Initial screenshots exposed hallucinated health interpretation
(top-center white player shield mistaken for boss bar) and face(world direction)
versus relative camera turn confusion; supervisor supplied explicit corrections.
No NPC or mission state was changed. Completed W combat images/receipts were
SHA256-verified onto a3950x mac-walker-w-archive before removing local copies
(113files/7directories); ignored archived-walker-w.json records all hashes.

W Walker victory and door22 opening: Luna navigated clear of the railing at
(25.41,-354.91,8.06), then stopped on supervisor handoff. First renewed root
tracked close slam genuinely cleared the boss and advanced reach_lair at
91kills/2primary/0precision/1death. Installed server remains1136cea; no staged
population-witness or boss-routing candidate installed. Compact proof is
`progress_logs/devils-lair-20260918-evidence/walker-w-clear.json`.
Measured lower-shutter hop replay passed13.52s; root looked toward(-.8,-.6)
and visibly confirmed door22 OPEN, then ordinary forward4s approached its
right frame at(19.2517,-359.5783,7.7134). This proves the scoped door operation
candidate works after genuine post-checkpoint Walker victory. W screenshot
w-door22.png and w-door22-inside.json remain ignored run evidence. Resumed
continuous Luna low chat for the interior route, bounded to Blast16. Superw7
expired normally after600s; healthw9 remains active.

W Luna post-Walker navigation reached the actual warm-lit pipe room at
(11.622427,-368.620148,7.705145), frame007. Several earlier labels claiming
interior entry were not visually established; retain only reviewed poses.
Luna then reversed direction and became tangled in central machinery; root
took controller ownership after explicit blocked handoff. A new measured
`tools/input_examples/routes/devils_lair_lair_approach.json` records the
confirmed entry; replay not yet tested. No bubble boundary crossed yet.
Healthw9 expired normally after600s; player retains increased maximums, but
renew bounded maintenance before further combat. W7super also expired.
Offloaded old aim directories and completed luna-w-walker:215files/41dirs,
verified all SHA256s at remote mac-old-aims-archive before local removal.

Root ordinary controls found the actual perimeter route past the machine:
south walkway(4.20,-376.97,7.71), west turn(-4.09,-369.70,7.71), north turn
(-5.24,-362.17,7.90), west hall(-14.57,-359.66,8.07), north hall
(-14.85,-351.00,8.10), staircase foot(-20.13,-350.38,8.64). North stairs
reach(-26.43,-334.48,14.55), east stairs/doorframe(-20.28,-332.27,17.55),
upper catwalk(-12.67,-329.15,18.13), then south and east into the skull-decorated
upper stair room at(-4.92,-338.19,18.14). These reviewed settled poses extend
the measured route; intervening pit/rail samples deliberately excluded. Still
Blast16/reach_lair, no boundary yet. Heading-only/movement is not gameplay
progress; controller Square also used to avoid the digital inactivity timer.
