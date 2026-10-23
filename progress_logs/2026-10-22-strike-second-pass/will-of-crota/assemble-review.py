#!/usr/bin/env python3
"""Summarize the fresh complete source census and bounded visual review."""
from collections import Counter
import gzip
import json
from pathlib import Path

out=Path(__file__).resolve().parent
census=json.load(gzip.open(out/'source-census.json.gz','rt'))
unique={(r['key'],r['variant'],r['index']):r for r in census['rows']}
local=[r for r in unique.values() if r['variant']==5 and r['key']=='7edbc161']
review=dict(scope='ordinary Director300/scenario80cb8120, maps0/9/10/11 state0; no Taken/remaster or difficulty-tier union',
 source_census='source-census.json.gz', source_unique_families=dict(Counter(str(r['variant']) for r in unique.values())),
 mission_unique_families=dict(Counter(str(r['variant']) for r in unique.values() if r['scope']=='mission')),
 family_absence_scope='No F6/F11/F40 in the complete selected ordinary scene roster. Other scenarios and native bank internals remain separate.',
 local_f5=[dict(key=f"{r['key']}:5:{r['index']}",name=r['name'],resources=sorted({b['sequence_resource'] for b in r['bindings']})) for r in local],
 fixed_actor_inventory=[dict(key=f"{r['key']}:2:{r['index']}",name=r['name'],scope=r['scope'],bindings=r['bindings']) for r in unique.values() if r['variant']==2],
 population_decisions=[
  'Retain finite reconstructed defense cohorts and support thresholds11/7/3; no source array length becomes desired count.',
  'IntroductionF2:51 and required finalF2:108 are separate incarnations of the same combatant. Source-specific tests retain zero-demand parents and exactly one enabled incarnation.',
  'Six optional hillside Cursed Thrall F2:92/94/96/98/100/102 retain positive optional policy and zero-demand parents; they are not a completion gate.',
  'Dropship pilots, dopplegangers, hillside/ground and optional wizard fixed definitions are separately inventoried. Some parent cohorts already carry dynamic demand; no positive unique required allocation has been proved missing.',
  'Source alternatives, desired demand, allocated/native membership, visible actors, consumed quota, real deaths and terminal/gate proof are distinct. No all-map activation or parent/support recovery was added.'],
 new_visual_coverage=[
  dict(recording='9i3btfPN3WI',source_version='2016 uploader-labelled PS3; exact patch/console not independently proved',samples=list(range(215,246)),observations=[
   '215–229 indoor defense;230–236 indoor travel.237 changes to outdoor Eliminate Fallen with Captain visible.',
   '237–244 Eris speaker icon at the outdoor warning boundary. No preceding icon in the sampled215–236 context.'],
   limit='Sampled frames and player/camera gaps; no native allocation onset, exact last kill or audible overlap proof.'),
  dict(recording='MteuwLxAqLI',source_version='pre-TTK PS4 with older Ghost performance; order/subtitle corroboration only',samples=list(range(300,332,2)),observations=[
   '300 Eliminate Fallen while still at the indoor/outdoor doorway.302–308 warning subtitle as the player reaches outdoor combat.',
   'Subtitle identity matches installed string30f28b47. No prior speaker shown at300; missing earlier frames do not prove universal silence.'],
   limit='Version-specific performance/choreography is not transferred to installed1.24.')],
 vo_decision=dict(new='63a7c9c8:5:9 md_010_60 at earned outdoor objective + initial wave, once across duplicate/reentry/retry',
  source='warning-source-proof.json and warning-action-identity.json preserve mode1, sole F55:24 dome_c prerequisite, zero authored delay and7.256s action',
  alternative='Exact native outdoor-entry callback could be later than the final indoor-clear boundary. Current best-effort event uses the existing earned transition; no fitted timer/FIFO.',
  omitted_local='7edbc161:5:25 phase04 dialog has mode0/resource80cc086a but its action audio_resource is ffffffff. It is subtitle-only in the installed bundle; no audible emitter is added.',
  minimal_input_limit='Consecutive valid native quota getters produce distinct serialized arrival/warning headers at the same virtual StartTick10000. Those instantaneous synthetic premises do not prove physical travel/combat time or audibility. Dense recordings supply event separation; exact native scheduling remains ungraded.'),
 music_decision='Keep cue3/bit2 indoor, cue1/bit2 outdoor, cue2/bit4 final chamber and native release. Repair only modern proposed/cancelled lifetime and explicit committed retry stop. Earlier weak cue2 motifs, bit8, intro and precise callbacks remain unresolved.',
 guides=[dict(url='https://www.ishtar-collective.net/transcripts/will-of-crota',finding='Later2017 narrative order puts the warning at the outdoor Fallen encounter; not PS3 patch proof.'),
  dict(url='https://www.cheatcc.com/guides/destiny-guide-walkthrough/expansion-i-the-dark-below-26/strike-01-the-will-of-crota/',finding='Original route separates indoor defense, outside Fallen/Baron, Ghost door, first Omnigul, hillside and final arena. Displayed publication date predates DLC and is not reliable version evidence.')],
 remaining_gaps=['Exact retail callbacks, all native actor allocation and audible playback remain unverified offline.',
  'Prior accepted native completion proves its sampled72-kill Terrestrial prefix/final completion, not every authored allocation or wipe/reentry. Reconstructed demand and consumed quota cannot be equated with that kill count.',
  'Read-only cross-lane review identified a possible post-modern-proposal published retired-zero getter rejected by generic interrupted script ingress. Reachability/retransmission and mission consequence require root-coordinated triage; no unsupported claim of an inevitable trap or speculative policy change.'])
(out/'source-and-video-review.json').write_text(json.dumps(review,indent=2)+'\n')
ledger=json.loads((out/'hypotheses.json').read_text())
results=[
 ('changed','Old modern interruption and queued projection stopped playing music before cancellation; real writer kept cue2 StartTick10000 after repair.', ['old-policy-reproducers.log','modern-stop-old-policy-control.log','retry-stop-omission-control.log','final-checks.log.gz'], 'Retain a matching current modern pending checkpoint via the existing shared predicate; stop explicitly only at committed retry. Legacy behavior stays covered.', 'High for reconstructed lifecycle; music-bit/callback choice remains lower confidence.'),
 ('corroborated-with-bounded-gap','Complete census213F1/55F2/218F5 (mission122/43/68), separate local families and parent/fixed policy reveal no independently proved missing positive required actor beyond final-life recovery.', ['source-census.json.gz','source-and-video-review.json','final-checks.log.gz'], 'Preserve counts/variants/optional fixed actors and zero-demand boss parents.', 'Complete roster audit; native allocation and every optional visible cohort remain unproved.'),
 ('changed','Real C06 retired-zero without qualified terminal leaves original finalG1 unavailable after Resume; living twin retainsG1. Repair renews only finalF2 and completes with genuine-shaped C06/C12 continuation.', ['old-policy-reproducers.log','actor-recovery-omission-control.log','published-ack-guard-control.log','will_second_pass_recovery-final.json.gz','final-checks.log.gz'], 'Retain exact generation/epoch/issued intent at proof reset, wait for admitted owner and publish only final F2; acknowledgement/retirement require a new accepted getter joined to successful published authority.', 'High for tested offline lifecycle; root triage covers post-proposal input edge.'),
 ('changed-vo-anchor-corroborated-music-order','Dense47 new A/B frames identify outdoor warning and corroborate existing route order; they do not discriminate support thresholds or competing final music bits.', ['sample-receipt.json','warning-action-identity.json','warning-misorder-control.log','will_second_pass_warning-final.json.gz'], 'Add warning once at the earned outdoor objective/wave. Retain existing first-reveal VO, final-boss music and population timing.', 'Medium event anchor; exact native outdoor-entry callback remains a stronger unresolved alternative.'),
 ('changed-and-corroborated','Complete local/native-family census finds main cue9 missing from producer map; local phase04 candidate has no audible resource. Raw mode/prerequisite and source action join qualify one bounded addition.', ['warning-source-proof.json','warning-action-identity.json','warning-omission-control.log','shared-vo-delta.patch'], 'Add only reviewed md_010_60 row/producer and independent source binding; cardinality71→72. Preserve mode1/F55 owner/native action delay and all prior rows.', 'High identity/source closure; no waveform identity promotion or audible claim.')]
for row,(status,finding,evidence,rule,confidence) in zip(ledger['hypotheses'],results):
 row.update(status=status,finding=finding,evidence_ids=evidence,candidate_change=rule,confidence_and_limits=confidence)
ledger['runs']=[dict(name='intake',outcome='existing suite passes; new modern writer and unavailable-final-life reproducers fail while living twin passes'),
 dict(name='candidate3',outcome='focused packages pass; one earlier test-only constructor-token type error retained in candidate-tests-2.log'),
 dict(name='six controls',outcome='all six deliberately fail their precise behavioral assertion; exact final source restored'),
 dict(name='final',outcome='48 top-level tests (21 Will) pass; production build passes; independent audio oracle/coverage unchanged')]
ledger['remaining_gaps']=review['remaining_gaps']+[review['vo_decision']['alternative'],review['music_decision']]
(out/'hypotheses.json').write_text(json.dumps(ledger,indent=2)+'\n')
