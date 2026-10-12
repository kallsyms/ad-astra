# Squad sensed sequence and cohort admission

Family1 C06 sequence numbers belong to a native squad cohort. Nexus ordinary306
left N/GEN and returned on the same primary connection. The first Servitor had
reached generation1/sequence39; the re-entry population published generation2,
then the client reported generation2/sequence1. The previous global sequence
comparison discarded that seed and sequences2..39. Later sparse reports omitted
generation, so the existing identity cache could not correlate the real final
quota at sequence103. This was a server admission defect, not an omitted native
generation or an unearned kill.

The independent [chronology and canonical ELF decode](../captures/rpcs3/analysis/20261009-nexus-sparse-generation/native-reentry-generation-chronology.json)
retain S05 authority2 followed 381.681ms later by explicit C06 generation2. The
[complete report fixture](../captures/rpcs3/analysis/20261009-nexus-sparse-generation/native-servitor1-all-report-bodies.json)
retains all142 unchanged C06 bodies: generation1 sequences1..39 and generation2
sequences1..103. The last report carries consumed quota1 and no generation.
There is no C0e or new C03 in this interval; C19/C20 scene-release traffic is
present. The wire chronology alone does not prove every in-memory core lifetime.

`selectedAccountCore.admitSenseSequence` scopes owned Family1 sequences by a
received native generation matching the typed expected authority. Retained
authority alone does not reset a sequence or establish native identity. The
first matching explicit seed can replace an older raw sense's highwater;
subsequent reports require increasing sequence numbers. Sparse reports before
that seed and explicit old/foreign generations cannot advance highwater or
invalidate current proof. Default/unowned squads and other families retain their
ordinary sequence behavior. Whole-packet schema, resource and service ownership
validation still precede every mutation.

Freshness identifies the exact record position within the admitted C06 batch,
as well as its sensor and sequence. A rejected old-generation or pre-seed row
can share both values with a later accepted seed. It cannot consume that seed's
proof or substitute its old quota when the mission input iterates the packet.
Both record orders and same-sequence sparse duplicates are covered.

Ordinary mission commands retain prepared authority before their frozen write
finishes. Therefore authority changes invalidate cached identity/freshness but
preserve raw received senses. A failed write without a native seed cannot create
a cohort. If a partial write delivered its squad demand and the client reports
the matching explicit seed, that getter independently acknowledges the native
cohort; retrying the unchanged burst preserves its proof and highwater. No
generation is copied from authority into the cache. Enrichment adds only the
previously received generation to the fresh delta and never replays old quotas.

Sparse reports are associated with the latest validated seed on the same
authenticated core and ordered C06 transport. The retained native interval
contains the seed before all102 generation-omitting reports of its new cohort.
This does not add an incarnation field to sparse wire records: fabricated or
arbitrarily reordered old sparse data after a valid new seed cannot be
distinguished by generation presence alone. Separate sockets do not share these
core-local caches, and existing lease/resource ownership checks remain required.

The regression drives all142 native C06 bodies through actual Nexus input,
script progression and effect publication, including real re-entry demand. It
requires stage1 until the actual final quota, then stage2 and next-Servitor
demand. Additional checks cover pre-seed highwater poisoning, late old seeds,
duplicate/ordered batches, whole-batch refusal, failed preparation and partial
write/frozen retry. Native recovery on the new binary is a separate check.

The public-population regression's initial cohort seed is grounded separately
in a [physical PS3 initial squad report](../captures/rpcs3/analysis/20261009-nexus-sparse-generation/public-squad-initial-generation.json),
which carries generation1/sequence1. Its later sparse reports still omit
generation. This fixture does not establish that every family's first packet
always contains a seed; owned pre-seed sparse reports remain inadmissible.
