# The Dark Beyond — second offline reconstruction pass

Ordinary171/dd37b124 only. The HUD now presents the installed **Find the Ghost**
travel objective after the exterior Hive clear, then **Defeat the Wizard** at
the owned Wizard-foyer trigger. The former policy skipped that travel objective.
Existing Court actors, quotas, music, speech, phase and completion predicates
stay intact. No new phase, timer, actor gate or shared framework was added.

Status: offline implementation complete, pending root review. No RPCS3, commit
or push. The [prior story report](../../2026-10-22-story-av-pass/dark-beyond/README.md)
remains historical evidence; its uncertain allocation/audio producers were not
converted into new policy.

## Questions and findings

[hypotheses.json](hypotheses.json) freezes four initial questions and the later
HUD question before implementation. New review used140 deterministic frames in
seven bounded windows of the two retained full recordings. Exact samples and
contact hashes are in [reviewed-frames.json.gz](reviewed-frames.json.gz).
This is sampled visual review, not continuous playback or a full enemy census.

| Question | Evidence and outcome |
| --- | --- |
| Is post-scan Accelerator allocation misplaced? | Primary154–186 and independent secondary804–836 retain scan-before-witnessed-Fallen order. Original535 independently has eight disabled/gen0 residents and zero-demand parents. Exact later enable callback remains unresolved; retain the existing earned-scan anchor. |
| Is Temple ending64 premature or prior8 wrong? | Primary636–666 places the earlier unique647.5–649.2 music landmarks after the sampled Wizard fight; secondary1636–1666 supports terminal then final Ghost. No new8/16/32 branch discriminator or earlier64 event. Existing policy retained. |
| Does local930567380.wav choose a drop producer? | Dense secondary912–922 shows outside Dreg combat, without a uniquely identified new drop or room-state callback. F5:40/41/42 still alias the same sequence/event/media. No new repeated announcement. |
| Do final Ghost/movie alternatives establish missing speech? | Source29/32 share one descriptor/event,30/33 share another, and the film owns28. The source/recording review supplies no new discriminator for an extra server speech start. Preserve current output and explicit gaps. |
| Is Find Ghost omitted before the Wizard objective? | Yes. Primary596–602 and secondary1574/1578 visibly show Find Ghost; Defeat Wizard appears later at616 and1606. The installed distinct F32:29 objective was missing from the runtime table. Corrected with a source-qualified foyer anchor. |

[Evidence review](evidence-review.json) records refreshed Prima/Ishtar sources,
each new window and retained platform/difficulty/commentary limitations. Full
media and earlier matches were reused in place; no download, whole-mission
extraction or new fingerprint scan. Media/video clocks and synthetic server
inputs remain unregistered.

## Source and corrected behavior

[court-objective-source.json](court-objective-source.json) pins five exact raw
installed resources and the earlier scoped graph. Independent re-parsing agrees
with its volume records:

- `7029bd3d:F32:29` is
  `phase_5_launchtubes.pf_trigger_ghost._player_objective`.
- `F29:49 pt_wizard` references earlier foyer `F58:65`, y−224..−193.
- `F29:48` references the farther Ghost-room `F58:69`, y−186..−156.
- Both objectives and these controllers belong to existing phase`732350ed`.

After the existing seven-actor Hive clear, the script enters its existing
`temple-court`, allocates Vurok/Court exactly as before and presents F32:29.
An owned current foyer49 report changes only the HUD to F32:32. The farther
room48, pre-clear reports, wrong scene and foreign player do not earn that
change. Duplicates retain the selected HUD and allocation.

The exact original retail callback is not recovered. Foyer49 is a best-effort
anchor supported by the installed named/phase/geometry joins and independent
recorded travel order. It is not permission to delay an unseen Wizard, gate
combat, force an endpoint acknowledgement or infer a native timing interval.

New journals retain `wizardApproached`; ordinary Resume preserves the earned
objective before and after the foyer. A missing field in a legacy Court journal
preserves the previous Wizard HUD, since that saved player may already be beyond
the new crossing. Committed retry resets the field while returning to the
existing Hive phase. No historical crossing or death is invented.

The previous complete246-row F1/F2 activity inventory remains25 used,109 ambient,
112 unresolved. Four repeated resident identity tuples remain unattributed.
Across the retained Moon catalogue,242 F5, two F6 and one F40 remain separately
scoped, with no F11. Candidate alternatives, public placements, native movies
and local controller aliases were not treated as additional positive demand.

## Validation

The new tests execute registered scripts, the native2665 ingress adapter,
production projection, committed publication and a successful selected writer.
They retain both complete encoded F32 authority records, check the installed
29→32 mapping, and verify unchanged Vurok generation and Court generation/seed.
Restore covers the new pre-foyer snapshot, earned approach, missing-field legacy
snapshot and committed retry.

[validation.json](validation.json) records exact commands and results. The
immutable baseline fails the new boundary because it publishes29 inactive and32
active immediately after the Hive clear. A farther-room misbinding and a legacy
rewind each fail independently. The exact candidate is restored after controls.
The restored focused suite passes167 cases /39 top-level tests, with zero
failures. The plain production server build passes. Coverage includes original
cold535, captured startup clocks, native
interactions/actor terminals, film, music, checkpoint and reward checks. A plain
production server build is included.

The frozen ten-step audio driver's gameplay steps remain identical; before and
after both have14 compatible/zero missing, five unresolved-action observations,
four outside coverage and316 weak observations. The
[before](before-audio-evaluation.json.gz) and
[after](after-audio-evaluation.json.gz) evaluations retain the unchanged oracle.
These aggregate counts do not score the corrected HUD boundary and do not claim
native audible or timing acceptance.

## Handoff and limits

[Source pins](final-source-pins.json), [exact patch](changes.patch) and the
[changed-file bundle](changed-files.tar.gz) reproduce the tested source over the
immutable baseline. Only four mission-owned files differ. No whole-repository
archive or shared file edit was made; local overlay hashes match remote tests.

The exact post-scan enable callback, ordinary/heroic census, optional Pike,
camp-warning alternatives, local announcements, native music predicates and
final speech alternatives remain explicit gaps. Existing native gameplay is
preserved without being relabelled as a new run. No live server, emulator or
assist was started; scratch is retained for root review.

Lesson: a visible navigation objective and an enemy allocation are separate
facts. Preserve existing combat while correcting an independently observed HUD
stage, and handle old snapshots already beyond the newly selected trigger.
