# Winter's Run FIFO collection

`tools/rpcs3_rsxfifo_probe.py` is an offline-tested, bounded read-only follow-up
to the retained [presentation wait](winters-run-presentation-fence.md). Winter8
qualified it against the same live `be149` emulator: the healthy arrival samples
were torn as running FIFO fields changed, and two later stalled samples were
coherent. See the [arrival baseline](../captures/rpcs3/analysis/20261010-winter-trial8/arena-arrival-and-healthy-fifo.json)
and [earned summon/stall receipt](../captures/rpcs3/analysis/20261010-winter-trial8/reinforcements-summon-aksor-stall.json).
This qualification does not establish the cause or a repair. It reads the exact Linux
`be149eae…` executable through procfs and Destiny1.24 through the standard
`rpcs3ctl.PineClient`. It sends no input, writes no memory, pauses no process and
uses no debugger or guest calls.

The exclusive gameplay owner may collect this evidence during a separately
authorized targeted Winter revisit. Use the measured earned Cinders door and
ordinary Current48→8 crossing in
`captures/rpcs3/analysis/20261009-strike-trials/winter/fresh5-earned-door-and-ash-boundary.json`,
then only already-qualified loaded-Ash travel from
`fresh5-assisted-ash-floor-hops.json` in the same directory. Preserve its failed
hop separately. Require native Current176 before this collector runs. These
receipts preserve past milestones; they do not restore saved progress, waive
prerequisites or prove a new full replay.

Run in the owner's Linux process namespace with its current PID, procfs start
ticks, selected user and full guardian owner. Host and container PIDs can differ.
Obtain fresh identities through the existing owned player/status helpers; never
reuse the archived Winter7 PID or owner. Stage the helper alongside the existing
RPCS3 tool dependencies and the exact contract
`captures/rpcs3/analysis/20261009-winter-fifo-review/be149-code-spans.json`.
The process SHA256, executable inode/device, all retained host-code spans,
ELF/program headers, PINE peer PID, guest UUID/opcodes, active local user,
stage36, Current176, guardian, camera4 and relevant roots are checked. ELF load
bias must agree across every PT_LOAD first page, including split RELRO mappings.

```sh
python3 /run/tools/rpcs3_rsxfifo_probe.py \
  --pid <current-namespace-rpcs3-pid> --start-ticks <current-proc-start-ticks> \
  --guardian <fresh-full-owner> --selected-user 0 --port 28012 \
  --samples 2 --interval 0.5 \
  --code-contract /run/contracts/be149-code-spans.json \
  --output /run/shots/winter-fifo-first.jsonl
```

The output must be new; an existing file is refused before peer or memory
access. A guard error records the partial result as `qualified=false` and stops.
Do not bypass a refusal, scan for a replacement pointer or automatically adopt a
new process/world. An unreadable or unmapped GET remains an explicit missing
field. Permission failure reading `/proc/PID/mem` is also a failed qualification.

The collector retains two marker words, the exact16-byte static command context,
FIFO PUT/internal GET/memory-watch and method fields, marker and GET IO-page
mappings, relevant configuration, main-memory size and at most64 bytes at GET.
It repeats the identity and bracket fields. `qualified=true, coherent=false`
means those fields changed within the sample: retain it as a torn snapshot.
Even a coherent result does not freeze the process or prove that the optional
GET bytes remained unchanged. Sample time is host collection time, not a guest
event timestamp.

The command-context end and cursor comparison reports raw capacity only. It
does not prove append success, callback execution or publication. Equal masked
PUT and internal GET describes the sampled queue position; a memory-watch match
does not establish the cause of the wait. A marker mapping to the retained ring
does not prove that its zero transfer reached the copy handler. Configuration
flags are observations, not proposals to change them.

Preserve the new JSONL with its helper/contract hashes, exact server and ELF patch
manifest, Current/scene/guardian and nearby trace chronology. Compare coherent
samples for marker, cursor, PUT/GET, memory-watch and mapping changes. The useful
next decision is which append, publication, mapping or handler boundary remains
unobserved. No forced completion, marker clearing, configuration change or
specific GPU/emulator fault follows from this read-only result.

The later [bounded PUT/current-cursor read](../captures/rpcs3/analysis/20261010-winter-trial8/aksor-fifo-tail1.json)
preserves two64-byte buffer tails with unchanged lifetime, context, FIFO and IO
mapping guards. Published PUT mapped to `33f90fc0`; current cursor was
`33f91038`. The difference alone does not prove a missed flush or jump patch.
No memory or configuration change follows from that observation.

Offline validation is in
`captures/rpcs3/analysis/20261009-winter-fifo-review/helper-validation.json`;
the small actual executable-header fixture is `be149-elf-program-headers.json`
there. The earlier archive `validation.json` remains unchanged.
