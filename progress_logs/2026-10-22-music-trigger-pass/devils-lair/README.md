# Devil’s Lair music policy review — 2026-10-22

This pass adds two missing later encounter policies. An earned live Walker report activates the source-linked `cue2` music State controller; completion retires it. After the defenders clear, a fresh live Sepiks report activates `cue3`, argument bit1, and the boss terminal retires it. Music cannot activate from an intro/immune boss report, stale reports or an interrupted phase. These are event-based reconstructions, without fitted delays.

The preceding accepted Refinery masks2/4, retained activation age, cage acknowledgement cleanup and committed-departure fallback remain unchanged. No VO, objective, enemy, reward or variant policy was changed.

## Music timeline and selected policies

| Passage/controller | Primary recording37Fs0kUmcK0 | Independent2014 sourceCLgXRlLVo9Y | Policy and confidence |
| --- | --- | --- | --- |
| Opening `music_intro01`, F5:32 | Recording begins in Refinery; loading/Rocketyard absent | Orbit/loading visible25–60s; Refinery180s | Preserve captured Playing/opening-objective start with argument0 and retained age. Original native snapshots retain the activation through later scenes. Weak intro waveform peaks do not justify moving it. |
| Refinery `cue1`, F5:0 | Mesh0/3 at5–25s;1/3 at60–100s;2/3 at105–190s; travel objective by200s | Mesh0/3 at360s;1/3 at480–600s; travel by660–720s | Preserve capture-backed console start1, complete retirement cohorts→2/4, and ordered final cleanup. Video speeds differ substantially; no elapsed-time policy. |
| Walker `cue2`, F5:1 | Blast entry240–250s; Walker combat320–380s; travel objective by400s | Walker combat780–1200s | New inferred policy: first fresh active Walker report in earned walker phase→marker0/bit1; qualified clear→255/bit1. Moderate confidence in stage association, lower confidence in exact callback. This bank changes shared State only, so it has no standalone waveform to match. Strongest alternative is an earlier arrival/engagement volume. Native8770 shows it stopped at initial Blast admission, favouring a later combat witness. |
| Sepiks `cue3`, F5:2 | Shielded boss/Fallen464–472s; active/vulnerable boss474–476s; matched68s passage landmarks473.803–525.189s; aftermath532–540s | Intro/remaining Fallen1280–1300s; inventory gap1305–1315s; Destroy Sepiks Prime/vulnerable combat1320–1325s; live boss1690s, aftermath1700s | New inferred policy: defenders must earn the fight, then a fresh live boss report→marker0/bit1. Terminal→255/bit1. High confidence in music/controller/phase, moderate confidence in exact report boundary. An intro/defender-clear callback remains an alternative. |
| `seq_music_ascent`, F5:33 | No source-qualified passage | Loading/space footage alone does not identify this action | Leave existing owner/policy unchanged. Authored action has7s delay/30s duration but descriptor supplies no direct stream. Native snapshots keep it stopped throughout captured opening/Refinery/Blast. Do not duplicate loading/cinematic-owned audio or turn its client action delay into a server timer. |

`music-context-*.json` and `music-*-boss-boundaries.json` retain precise sampled source times and hashes. Samples bracket visible state, not uninterrupted first/last actor visibility. The secondary source continues into another mission after Devil’s Lair; its audio query is explicitly limited to the first1800s with unchanged sample zero. That older Ghost/balance version is used only where installed waveform and event-order evidence agree. Neither model audio listening nor fingerprint offsets establish audible onset.

## Independent audio and bank evidence

The second source strongly matches the source-linked Sepiks playlist:

| Installed media | Matched source support | Distinct landmarks | Interpretation |
| --- | --- | ---: | --- |
|268359393.wav,68s|1330.062–1368.886s|7|Opening candidate alignment1309.954s; visual producer obscured by menu. |
|41570371.wav,152s|1378.011–1528.570s|210|Next authored playlist item, alignment1377.942s. |
|41570371.wav,152s|1530.079–1681.496s|132|Same item looping, alignment1529.963s. No extra server activation is needed. |

`bank-event-paths.json` preserves hashes, raw field offsets and graph edges. Cue3’s primary event1f29e782 sets State `d72f1b3f=6277173e` and plays inner Switch3c124261. Explicit normal Switch value4c66e1f7 (allowed bit1) reaches a68s opening, then a152s item with8loops, then its trimmed exit. Its secondary event55e4dffa selects exit value2f056c5d, includes a client-owned30000ms Stop and resets State to37798a64. That delay remains in the bank.

Cue2’s130-byte bank contains only SetState actions: primarycfd86ee7→active value6277173e, secondary33fe150d→reset37798a64. This can affect music already playing elsewhere; waveform absence cannot reject it. The common State values also occur in cue1 and other strikes. Global mix/bus consumers remain outside this local-bank proof.

The actual writer publishes the old State controller stop in an earlier S05 stage than the new controller start. Separate durable effects and an explicit header-order regression prevent reset-after-start clobbering. Refresh and supported same-activity replacement retain arguments, source and activation age; VM reopen does not reconstruct authority lost in a cold server restart.

## Verification and limits

`old-script-control.log` records both new positive checks failing against the preceding accepted script, specifically for absent cue2/3 output. The final focused cohort and hashes are in `validation.json` and `focused-checks.jsonl.gz`. New checks use canonical source-schema C06 inputs through actual ingress, the registered script, projector and selected writer. They test withheld defender completion, immune intro reports, duplicate/stale reports, retained refresh, confirmed interruption/respawn, cancellation, replacement-core construction, terminal cleanup and separate State publication stages. Existing gameplay tests remain independent.

`runtime_driver.go.txt` is the archived report-only Go driver, run only in exclusive remote scratch. Before/after use the same94-step ordinary contract input path, without an export flag or invented recording-clock registration. The reviewed239-observation ledger and coverage are identical: feedback changes from5possible bindings plus3unknown-action observations to8possible bindings.231identities remain unscored. Native sequence-to-event role qualification remains explicit, so this is not a verified audible playback or timing score.

Bulk media stays remote. No RPCS3, new download, Ghidra lease, commit or push was used.
