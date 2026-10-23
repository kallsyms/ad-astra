Produce a concise enemy-arrival and spatial evidence ledger for the attached retail Destiny Garden's Spire frames, original seconds 530–649 inclusive at 1 fps. All 120 samples are attached. This is a bounded follow-up to an exploration that timed out without an answer; do not repeat broad exploration. Use gpt-6.1-sol only; no other agents, web, captures, server code or gameplay. Read only this workspace and write only scratch/ plus your final answer. No audio is supplied; paraphrase only visible subtitles.

Prioritize observed enemy arrival clusters, entry directions/doors/platforms, composition lower bounds, last visible kills, temporary door changes, and elapsed intervals. First visibility is not necessarily creation; last observed death does not prove whole-group clear. Do not infer a fixed engine timer from one playthrough. Cite the endpoint observations for any elapsed interval and leave unseen endpoints unknown. Package names are candidate IDs, not proof of a visual match. geometry/map-9.json, encounter-graph.json and sequence exports are available. Use at most THREE focused source/tool queries, apart from viewing supplied images. Do not exhaustively read every source. Native squad definitions may be absent; retain unknowns rather than guessing. A visible subtitle need not reveal earlier server arming.

Return ONLY JSON, at most roughly 1,500 words, with:
events: at most 12 key records {id,time_interval,observation,frames};
waves: at most 6 candidate arrival clusters {id,arrival_interval,visible_composition,entry_location,candidate_native_ids,last_observed_kill,clear_status,delay_observations,uncertainty};
spatial_findings: {candidate_correspondences,registered_player_xyz:null,limits};
camera_review: list of {probe,matching_features,mismatches,accepted,reason};
subtitle_cues: short paraphrases with frame intervals and unresolved trigger candidates;
unresolved: at most 8 important gaps.

Intervals use integer source-video seconds. Preserve ambiguity without expanding a generic checklist. Concentrate on actionable observations. Do not provide a long description of every bullet hit or HUD number. All camera positions are hypotheses unless independently checked against unused landmarks. The 26-pixel top timestamp strip is outside the original 640x360 gameplay image.

This is the focused baseline without added physical geometry or camera probes. Use the authored source atlas only; no geometry rendering. camera_review should be empty.
