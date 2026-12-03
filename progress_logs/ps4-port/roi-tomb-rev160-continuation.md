# 2026-12-02 — prepared earned Tomb lower-landing continuation

Prepared an isolated internal earned-state continuation for the existing native Titan after all three vault-door stages were earned. This is not retail checkpoint parity. No client/server was started or stopped, no controller input was sent, and no original database, profile, renderer, provider or catalog was changed by preparation.

The immutable original backup has SHA256 `3a9ee037489c3962a2049570241b47b0df7e9ab989b9ff561c0e610aa3db2f1d`; read-only `quick_check` passed. Its exact serialized snapshot has SHA256 `91fdfecea954186843f08c8e72f57ecee8b9e06d15dd6550e499a81f742a2222`, revision 160, stage 9 `enter-siva-chamber`, slice 152, scene epoch 13 and observation epoch 5. All nine original gates, seven deaths, zero kills and empty pending outbox are retained. Owner equality is enforced privately; account/profile data and database contents remain on the approved hosts.

The isolated source is epyc2 `~/d1-ps4-lab/roi-campaign/tomb-native/rev160-private/src`, copied from the complete native-tested rev144 private baseline. It retains that baseline's three private startup/admission hooks. The scoped refresh includes current campaign Go policy, Tomb mechanics, Tomb escape scheduling, campaign JavaScript and its definition. Subsequent Axe ingress changes are excluded from this frozen candidate.

Original script `9b30608f71181cfb7b00ea7b880985e38be08c0f571e808688a2d3722ed4ded3` and capability definition `fe18139dac379685ee75fce94f29368718b965c108be550a3786b828d98513f1` are pinned. Candidate script `89501d6221c6078fca4a1cffb23dbaf83465f1db0f14bd0534d024b6b0af7066` retains that same capability hash. The ordinary runtime atomically records `script.reloaded`; the helper verifies exact state, Seen and pending equality after that reload. An ordinary observation restart then requires fresh Current, owned F12 Ready and Started. The original instance remains the same. No unearned trigger, kill, scan, award or quest transaction is supplied.

Both initial and playable F16 admission select phase 5 (`cd69a187`), slice 152 and authored lower spawn group `23b316d7`, before the three already-opened doors. After real-shaped fresh admission, all four physical door leaves are republished open on their source motion channel. The independent source F4:9 `nutblocker_arena_object` is withdrawn after earned chamber-door opening. New countdown/marker behavior is included; actual native passage and later encounters remain the controller's validation work.

The frozen runnable package is on a3950x at `~/d1-ps4-tomb-20261202/tomb-rev160-native`. Its server binary SHA256 is `b1a2dd80d8c398fcabe050d26d0c88377225556cefa13f1fde620edc32da24d7`, verified identical to the epyc2 build. `startup.sha256` pins the binary, untouched copied database and exact receipt. Both launchers pass `bash -n` and refuse active original/rev144 Tomb pairs. They preserve the existing provider and renderer; the new copied profile is under `trial/home`.

After the sole Tomb controller stops the old pair, the prepared commands are `./start-server.sh`, then `./start-client.sh` from that directory. New names are `d1ps4-tomb-rev160-server` and `d1ps4-tomb-rev160-client`; traces go to `state/traces-001` and renderer logs to `trial/console.log`. No new container PID exists from preparation. The controller must qualify the actual new process and rebind its helpers to the new container/profile. The full private `README.txt` records startup paths and guards without copying secrets into this repository.

Validation passed in the isolated source:

- Fresh Orbis-shaped admission, strict old/new source-version negatives, exact original instance/state preservation, all other database tables unchanged, lower F16, earned leaves open and independent blocker withdrawn.
- Exact current coordinator versions of `roi_campaign_tomb_forge_test.go` and `roi_campaign_tomb_respawn_test.go`; the Tomb/recovery cohort passed in 0.763s.
- Countdown/escape policy and native presentation tests; game escape cohort passed in 0.261s.
- Recovery race test passed in 5.941s; pinned staticcheck v0.8.1 for BAP/game and the final server build passed. The final normal cohort and staticcheck include the cosmetic lowercase error-string repair.

The complete runnable handoff was sent directly to `/root/tomb_chamber`, which owns all a3950x Tomb controls and lifecycle. Preparation is frozen at handoff; no native passage or combat acceptance is claimed here.
