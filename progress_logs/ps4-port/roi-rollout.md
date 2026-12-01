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
