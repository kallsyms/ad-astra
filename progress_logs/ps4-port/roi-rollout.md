# Rise of Iron implementation and playthrough ledger

Work started on private branch `ps4` at `76634cb0` for CUSA00219 01.33, build 56578. A returning Hunter authenticated and walked in the Cosmodrome in two independent runs. Those runs establish a base-game control for this rollout. [Trial record](../2026-12-01-ps4-port.md#first-controllable-cosmodrome-spawn)

| Scope | Owner | Evidence required |
| --- | --- | --- |
| Main campaign | campaign | King of the Mountain, The Walls Come Down, The Plaguelands, Download Complete and The Iron Tomb. Check NPC hand-ins, quest advancement and receipt of the final reward. |
| Strike | strike | The Wretched Eye. Distinguish Kovik's terminal from the pursuing Ogre. Inventory revised strikes under their separate Director identities. |
| Raid | raid | Wrath of the Machine, normal. Check Vosik, Siege Engine and both Aksis encounters, including player-specific roles, checkpoints and rewards. |
| Build-specific catalog and admission | catalog | Resolve installed normal Director variants, scenario ownership and sensor identities. Exercise registration on the actual serving path. |
| Native access | access | Inspect registered add-ons and the trial account. Establish the normal Director launch and its prerequisites. |
| Test assists | assists | Qualify health and super on a live owned Orbis player, with bounded lifetime, guards and teardown. |
| Integration and review | coordinator | Review source contracts, test the combined tree remotely and record the specific milestones the client reaches. |

The heavy build, extraction and emulator work uses the existing private Linux lab. Each worker owns its extraction directory. The access worker holds the single PS4 gameplay lease until transferring it to the assists worker. The license, character level, Director availability, successful admission, player movement, encounter completion and reward delivery are separate observations.

The walkthrough reference lists five main story missions. Sony also lists a new raid and strike, as well as remastered strikes. [Campaign and walkthroughs](https://www.destinypedia.com/Rise_of_Iron_Campaign) · [PlayStation expansion listing](https://store.playstation.com/en-gb/product/EP0002-CUSA00568_00-DESTINYRISEIRON1)

## Integration observations

The installed normal Director entries are 387, 389, 391, 393 and 395 for the five story missions in campaign order, 426 for The Wretched Eye and 380 for Wrath of the Machine. Each needs its own native admission, controller inputs and completion evidence. Opening a package catalog or running the encounter reducer through its final phase demonstrates neither native control nor reward delivery.

The first combined test exposed a legacy catalog regression when the new quest sword was added. Public definitions may describe the sword, but PS3 publication must still resolve the item in the PS3 index. The Dreadnaught spatial review also fingerprints `activity.go`. Changes there check the client build during selection and route social interactions for activities without a mission script. The scripted Dreadnaught uses neither the new social dispatch nor an Orbis-only selection. The reviewed door, lifetime and failed-plan recovery paths are unchanged and their activity-source fingerprint was updated.

The first native trial with a higher-level Hunter uncovered two omissions in the Orbis investment response. Its account subscription omitted the persisted base-game offer and its runtime item omitted the subclass talent grid. The public Full Purchase offer is slot 16 in the PS3 cache and slot 13 in the Orbis cache. Six base subclass grids match by installed node identities, ability references and progression curves. These data joins are independent of expansion ownership. [Access preflight](roi-launch.md) · [Assist evidence](roi-assists.md)

A disposable level-40 returning-character fixture reached orbit and opened the normal Earth Director. King of the Mountain displayed **Requires Rise of Iron**. The offered Cross action was **More Info** and opened the **Destiny – The Collection** purchase/code screen. The client stayed in orbit and sent no gameplay admission request. This directly establishes the live blocker on the available account. The fixture supplied base-game history for navigation and earned no expansion progress.

| Component | Strongest evidence so far |
| --- | --- |
| Five main campaign activities | All five normal selections resolve their own installed source and publish their native entry event through the ordinary selection handler. The offline server constructed every authored scene and projected every scripted stage. The Iron Tomb tests cover the two reactor cells, axe attachment, three Remnants, escape and the ending blackout. [Campaign report](roi-campaign.md) |
| Campaign rewards and NPCs | The thirteen quest steps, ordered NPCs and three distinct Temple braziers have persistence tests. The Tomb blackout and the later sword ceremony are different native films. Full heavy inventory sends the earned sword to the Postmaster. [Quest findings](../../notes/ps4-quests.md) |
| The Wretched Eye | An encoded current-generation Kovik kill goes through the serving handler and creates an award. The test follows Results through inventory delivery on return. A separate chest interaction consumes the carried Skeleton Key and grants an item exactly once through retry. [Strike report](roi-strike.md) |
| Wrath of the Machine | The durable encounter script and native opening population are exercised offline. Several later encounter actions still lack physical producers. Ordinary raid launch remains disabled. [Raid report](roi-raid.md) |
| Native test assists | Vitality was raised, read back and restored on an owned Hunter. The player cast and fired Golden Gun with ordinary controller input, recharged naturally and cast again. One bounded charge refill allowed another cast and shot. [Assist report](roi-assists.md) |

The definitive expansion admission observation is preserved in the [native Director screenshot](roi-assists-king-blocked.png). Zero of the seven requested expansion activities have a native clear on this setup.

The control destinations exposed a second issue. The Hunter moved, cast Golden Gun and fired in the opening Cosmodrome mission. Tower accepted a normal launch and host setup. A repeated trial confirmed the corrected Tower scenario hash on the wire, but the client timed out loading its first private scene and never created a local player. Cosmodrome patrol accepted launch and failed in a native resource lookup before a player spawned. These outcomes distinguish the two base-game loading problems from the earlier expansion purchase prompt. [Changed-build Tower result](roi-assists-scenario-result.json) · [Native trials](roi-assists.md)

The campaign tests verify the earned completion notification for The Plaguelands and The Iron Tomb and independently exercise the Fall and Peace films. The available client could not show whether it automatically selects the corresponding successor after either notification. The raid source work additionally identifies what the opening monitor reports and which Siege Engine repair parts belong only to Hard mode. [Foundry report](roi-raid.md) · [Siege Engine report](roi-raid-siege.md)

The combined server suite, BAP lock-order checks, PostgreSQL DB/account race checks, Go vet and pinned staticcheck passed. The tools suite passed 413 tests, the assist suite passed 13, and the inventory model and browser checks passed. Race instrumentation exposed short wall-clock deadlines in two simulated raid transport failures. Both fixtures now use an explicit failing writer. Five repetitions of the entire raid cohort with race instrumentation passed. The temporary database container and emulator trials were stopped. The private catalog and platform services were returned to their initial stopped state.

On the corrected tree all 2,083 BAP tests passed with the race detector. The rerun used one compiled race-enabled test binary and twelve disjoint groups covering the complete test list.

## 2026-12-01 — first ordinary King launch

On the previously tested level-40 Hunter, the native Director replaced the Rise of Iron purchase prompt with its gear requirement after the server published the account's verified offers. In a separate gameplay copy, equipping ten level-appropriate items through inventory raised Light from 0 to 300. The normal Director card showed recommended Light 280, accepted selection and offered Launch. Launch played the opening film showing Saladin approaching the Iron Temple. At the time of this observation the client was still in `activity:watch_video`. The next gameplay witness is an owned player body responding to controller input on Felwinter Peak. [Account update on the wire](roi-campaign-live-offer-receipt.json) · [Equipped item sources](roi-hunter-gear-fixture-source.json)

At 18:44:22 UTC the client reached `physics_join` and `in_world`. At 18:44:58 it displayed **Capture Vostok Observatory**. A 900 ms forward controller input moved the owned Hunter about 4.5 map units across the snowy approach. No assists were active. This verifies normal Director launch through on-foot control for King. The weapon HUD and the subsequent objective still needed a gameplay check at this point.

The subsequent normal launch used the corrected lower landing and equipped weapon model. The Hunter fired Hung Jury with ordinary controller input. A separate station-spawn trial showed Dregs and a Shank dealing damage. [Native playthrough evidence](roi-king-native-playthrough.md)

For the rest of this rollout, the user selected `gpt-6.2-sol` for newly dispatched workers. Keep the xhigh reasoning setting. Existing workers retain their sessions through their current assignments.

## 2026-12-02 14:05 UTC — native solo playthroughs

| Activity | Furthest verified progress | Next gameplay check |
| --- | --- | --- |
| Main story | King and Walls each reached Results, paid one award and advanced the same Hunter's quest. Both proofs used multiple play segments. At the Temple, Saladin accepted the hand-in, all three braziers gave credit and the player walked through the tomb doors to Tyra. The ordinary Tyra transaction claimed `3345400587`, granted Eyes Up (`3021092578`), and advanced quest slot 159 to 600. | Speak to Shiro, launch The Plaguelands and play the remaining three missions through their hand-ins and final reward. |
| The Wretched Eye | Destroying bunker nodes A/B/C opened the inner door. The player crossed it, killed the Captain and walked into the Cyclone. The checkpoint retained 11 kills and zero awards. A subsequent segment reached the lower silo floor. | Destroy D/E/F, scan the Ogre, defeat Kovik and verify Results, reward and return. |
| Wrath of the Machine | A Hunter and a separately prepared Titan each collected four Voltage charges and deposited them in the right generator. On each solo run the device reached 25%. The Titan's quarter was earned again from zero. A separate diagnostic throw hit the ground. | Charge the generators, land an attributed SIVA hit on Vosik and play the remaining encounters through rewards and exit. |

Campaign receipts include [King](roi-king-native-completion.json), [Walls](roi-walls-native-completion.json), [Lighting Our Way](roi-iron-temple-native-lighting.json) and the [tomb doors](roi-iron-temple-native-doors.json). The strike's [Cyclone crossing](roi-wretched-cyclone-native.md) records the earned instance and the renderer failure that split the run. The [raid journal](roi-raid.md) and [charge observation](roi-raid-charge-ownership-observation.md) preserve the distinction between earned generator progress and the separate throw experiment.

### Shiro and the first silo node

The same Hunter accepted Shiro's Rise of Iron dialog. Vendor 120, event 11 claimed Eyes Up once, granted The Plaguelands (991959023) and advanced slot 159 to 700. In the separate strike trial the same solo player reached a lower firing position and shot node D. The native target took damage, retired, and the server saved A/B/C/D at revision 331 with 11 kills, 23 deaths and zero awards. E and F were still active.

### Integration check

The combined Go suite passed on a private remote source snapshot after reviewing two stale fingerprints in the mission door audit. The change in `story_command_state.go` validates explicit family 12 player references; the reviewed family 4 and family 22 device command helpers retain their existing target selection. The change in `activity.go` preserves a reserved PS4 party member's matching activity selection before admission; it leaves the reviewed event producer and failed-plan retirement path intact. Updated the references in the two live door catalogs. The Go run included all packages, with 38 reporting tests passed. The BAP package ran in 155.374 seconds. This was the integrated snapshot taken during the silo and Temple runs. Later worker edits need their own validation.

### 2026-12-02 17:33 UTC — native playthrough evidence

| Activity | Furthest earned gameplay event | How the run started or resumed |
| --- | --- | --- |
| The Plaguelands | The Hunter scanned the corpse in the Rocketyard, entered the Foundry, killed all 14 required groups and crossed the exit trigger. The next objective is Capture the Bunker. | Shiro issued the mission to the same Hunter that completed King of the Mountain and The Walls Come Down. The Foundry encounter was cleared on one life after earlier retries. [Campaign journal](roi-campaign.md) |
| Download Complete | The two Overwatch interactions, Atrium console and shaft descent registered. A closed engineering door had blocked the drop. Once opened, ordinary movement fired the descent trigger. Nine Cabal appeared on the lower archive floor after correcting their firing positions, and real kills registered. | Independent level-40 Hunter with prior quest prerequisites supplied. The archive trial resumed a copied, earned mission state after the server fix. [Download journal](roi-download-native-playthrough.md) |
| The Iron Tomb | Two distinct reactor cell pickups and placements registered. The Titan continued on foot through the Doomed Sea and entered Archon's Keep, advancing to Reach the SIVA Complex. | Independent level-40 Titan with earlier quest prerequisites supplied. The character had earned neither the Tomb reward nor the later sword ceremony at launch. [Tomb journal](roi-tomb-native.md) |
| The Wretched Eye | All six nodes retired, the three upper guard groups cleared, the player crossed the opened silo door and the Ghost scanned the Ogre. The original encounter sent generation-bearing updates for Kovik. A fresh join from that earned scan produced eight additional add kills but omitted the boss generation in its updates. | Segmented normal strike. The post-scan continuation keeps its own statistics and has zero awards. A native Kovik kill, Results, reward and return remain open. [Cyclone journal](roi-wretched-cyclone-takeover.md) |
| Wrath of the Machine | On a fresh Titan, four genuine Voltage pickups and a right-generator dunk produced a physical 25% reading. Vosik appeared after the first deposit. The device stayed at 25% on that attempt. | Normal, solo Director launch. Earlier Titan and Hunter attempts separately reached 25%. Each attempt began at zero. Retail solo footage establishes feasibility. Later encounters and rewards still need a private-server playthrough. [Titan journal](roi-raid-titan-native-v3.md) |

The private 17:34 UTC source snapshot passed all Go packages across reruns. Its first full invocation timed out seeding the House of Wolves showcase item on the shared build host. On a second invocation that test passed, and the departed-auxiliary test instead saw an extra queued batch on a freshly admitted connection. The latter passed 35 isolated repetitions. A third run of the entire BAP package passed in 170.501 seconds. The cause of the intermittent queued batch remains open. These earlier runs do not qualify subsequent source edits.

### 2026-12-02 18:40 UTC

- Download Complete reached its ordinary Activity Rewards screen with 34 kills and 14 deaths, then returned to Orbit. One completed activity result persisted before Results and after Orbit. The starting fixture already had the Download step, and no item was added. [Completion receipt](roi-download-native-completion.json)
- The main Hunter crossed into Lords' Watch from the Foundry on foot and dropped onto the lower road. The client later returned to Orbit for inactivity during travel, after the last verified combat event. The earned Capture the Bunker state is preserved. The independent Iron Tomb Titan passed the Forge door and reached the Warrens preload before a host rendering failure. [Tomb journal](roi-tomb-native.md)
- The Wretched Eye Hunter fired ordinary weapons and Golden Gun at the identified Kovik. The client reported a nonretired body vitality code of 14. The boss remained alive when the emulator stopped in the renderer. Independent package extraction and shader dataflow analysis tied the strike and two Tomb failures to genuine, live guest shader buffer reads. [Graphics source analysis](roi-renderer-srt-gcn-dataflow.md)
- In one Wrath run, the Titan filled the left generator and charged the right to 50%. A corrected observer saw the actual Max Voltage effect before the right deposit and saw it disappear after the accepted use. [Ownership observations](roi-raid-charge-ownership-observation.md)
- A second private integration snapshot taken during these trials passed all 38 tested Go packages in one invocation, including BAP (169.056 s) and game (51.803 s).

### 2026-12-02 — solo Wretched Eye completion and campaign travel

- The Wretched Eye Hunter defeated Kovik after resuming the earned Ogre scan. The native boss retirement and kill report produced one completion award. Results displayed 21:49 but both scoreboard tabs stayed empty. A normal return to Orbit delivered both awarded items to the backpack. The run used bounded player vitality and Golden Gun assists. [Native completion and screenshots](roi-wretched-kovik-native.md)
- Wrath's Titan reached four accepted charges on each of the left and right generators and one on the bottom in the same instance. Each accepted quarter followed four native Voltage contacts and a physical station use. Three further quarters are required at the bottom before the shield encounter can be tested in this run. [Foundry gameplay journal](roi-raid-titan-native-v4.md)
- Iron Tomb's Titan crossed from Archon's Forge to The Warrens on foot after the emulator command-processor scheduling fix. A later native death respawned the Titan in The Warrens. The next region, Site 6, had begun preloading. [Renderer evidence](roi-renderer-ce-de-scheduling.md)

### 2026-12-02 — Site 6, Foundry charges and strike Results

- The main Hunter entered Bunker Triglav on foot after clearing the Foundry. The native client selected the bunker region and displayed the updated location. The guns still require gameplay. [Bunker entry](roi-plaguelands-native-bunker-entry.jpg)
- In the separate Iron Tomb trial, the Titan reached Site 6, deployed Ghost at the upper console and walked through the opened elevator door. After a native death the Titan retraced the approach and reached the floor below the ramp. [Tomb journal](roi-tomb-native.md)
- Wrath's Titan earned the remaining three generator quarters and picked up a SIVA charge. The first charge expired before any boss hit registered. [Native continuation](roi-raid-titan-native-continuation.md)
- A separate Wretched Eye presentation run used the original earned award and the ordinary Playing and Countdown sequence. The native Activity Rewards tab displayed the Hunter's 27 kills and both original item tooltips. The Mission Summary tab retained its blank player section. [Results screenshots and trace](roi-wretched-results-framing.md)
- The private integration snapshot `native.dec02-2012` passed the complete Go test suite across 38 tested packages. Later changes to raid recovery and the Tomb respawn selection postdate that snapshot.

The settled Wretched Eye screenshots subsequently showed the complete Mission Summary in both presentation trials. The apparent ring moved with the controller cursor. The second trial used the ordinary sparse reward record and displayed both tabs, including the Hunter's player statistics and the two original reward items. [Results evidence](roi-wretched-results-framing.md)

In Wrath, the native dispensers produced a fresh charge at each generator after all three reported the lower endpoint and then full again. The Titan picked up a right-side charge with Square and threw with R2 at Vosik's upper body. The activity client reported shield code 13 on `9248431d:2:50`, sequence 42, in C06 frame 1629. This is the first verified partial shield hit on our server. The earlier all-full snapshot preceded that hit. [Foundry shield criteria](roi-raid-vosik-shield-reachability.md)

The raid Titan completed the shield phase through ordinary SIVA Charge throws. The native shield reached zero and subsequent weapon damage lowered the body meter. The encounter initially consumed body code 14 but stayed at the corresponding health when the client subsequently reported codes 13, 12 and 11. Correlate the client reports with the game event journal before treating any decrease as applied to the script. [First native vitality receipts](roi-raid-foundry-native-vitality-receipt.json) · [Damage evidence](roi-raid-foundry-vitality-observation.md)
