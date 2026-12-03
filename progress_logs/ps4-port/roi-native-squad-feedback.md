# 2026-12-01 — build56578 native squad quota consumer

This read-only pass qualifies how F1 sensor80800357 field10 is produced. It
changes no server authority, quota, generation, client state or gameplay build.
The original King quota/source audit remains
`roi-king-native-upper5-quota-preflight.json`; its actual reports must be joined
to this consumer before attributing a stalled objective to a counter defect.

`tools/ps4/squad_feedback_contract.py` reproduces the compact contract in
`roi-native-squad-feedback-contract.json.gz` from the exact normalized56578
ELF SHA256672f03411c0503dfbcda804cbb9fb27cdd9a8d73a8bcb71bf0c4f688073b0833
and native wire-descriptor SHA256
50c1bc63f03c627e555c54d88559fe3e5bf644f5ad0eabe7b62949ee3c53372d.
Both inputs remain private lab artifacts. No patched ELF is used.

Native runtime808007bc/GUID9cd9fcad registers through registry192d9f0,
class handle2699760 and GOT191a2d8. Initializer3559ce keeps that class register
until355bb7, then installs the eight-method table1916730 at355bc0. GetSense
105230 returns runtime+1ac. The independent native wire descriptor places the
consumed child at root+28, hence count1c8 and eight int32 elements1cc+4*i.

Allocation102c10 computes each request as
`max(desired[i] - consumed[i] - currentMembers[i], 0)`. Its member count helper
103f70 includes only records whose member+50 is -1. The increment callback
1053f0 searches the runtime's actual member-reference list at27c, resolves the
matching member's template ordinal through1390b0 (live component+a68), and
increments exactly that element at10543c.

That callback is invoked through1380c0→17abb0 only when the member has an
attached squad reference at+28 and its+50 is -1. The removal entry first checks
flag20 and marks it afterward, protecting its normal path from a repeated
notification. A C12 kill is not a direct invocation of this callback. This pass
also retains the427620→1380c0 call, but does not name every caller's death,
corpse or cleanup policy from its address alone.

Consumed quota is broader than a kill count. Allocation result0 also increments
the selected template at10308d; result2 stores the created member reference,
while result1 is a separate unsuccessful/deferred outcome. The contract records
these numeric branches without assigning every failure reason. Function104070
can consume remaining unallocated allowance without retiring a member.

Authority generation at+44 is compared with sensed generation+1ac by103b80.
Equal generation returns directly. A changed generation calls1c39e0, resets
the sensor, assigns the vector count and zeroes its elements. This provides no
reason to increase desired count or change generation after an ordinary kill.

Field3 has a different producer:105330 iterates member references and sums
138190's reference-selector equality predicate (runtime274 against member14c).
It does not inspect health. Its0→1 transition alone cannot establish either an
alive total or consumed quota.

The exporter passed on the exact inputs. Five independent controls reject a
changed consumed-child offset, count width, element stride, generation offset
and wrong executable; see `roi-native-squad-feedback-validation.json`. Python
compilation and focused diff review passed. No emulator run or native quota
completion is claimed by this static pass.

### Later read-only live-binding support

The controller owner resolved copied runtime references through the bounded
native allocation manager, rather than accepting the original asset's default
runtime. The manager is module RVA25d9b50; its second array starts+80 with
56-byte records and capacity1024. Creation1d7850 fills each record's runtime
TagRef at+20, resolves its resource+offset, then writes the allocation handle
into live runtime+20 at1d7ae6. The original config runtime at asset+112 retains
handleffffffff and is not evidence of an absent gameplay allocation.

Member references are8-byte(serial,tagged-handle) pairs. Native71f60 validates
their serial against the current pool record before returning the handle.
139230 returns member+3c as the physical entity handle; it indexes the common
object pool directly, rather than the component accessor pool. That object's
full handle at+c must match, and its generic position vector is+e0. Separately,
1390b0 resolves member+40 through the component accessor pool and reads+a68.
Member+40 is therefore a component handle, not a weak-reference pair or an
asset definition address. The component's selfhandle+24 and physical owner+2c
can be checked before using its template ordinal.

All native code addresses above and in the source contract are module RVAs.
The ordinary live guest base is400000. The first read guard correctly stopped
when an unbased data RVA addressed a string; adding the independently verified
image base resolved the expected manager. No scan or speculative dereference
was used after that failed guard.

The owner subsequently found all four required King runtimes with desired[1],
consumed[0] and one validated attached member each. Direct physical object
resolution placed those actors along the upper route, explaining the empty
lower authored platform without an allocation fix. The owner retained private
source/member/position receipts under the trial's `king-control` directory and
continued normal movement for fresh terminal→later-consumption evidence. This
support pass did not control the client or change any game state.

The additional bounded native instruction/function fingerprints are retained
in `roi-native-squad-member-binding.json.gz`, reproduced by adding
`--binding-output BINDING.json.gz` to the same exporter. It records the copied
runtime path and separate member/physical entity/component handles explicitly.
