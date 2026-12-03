# Constant engine publication order

## 2026-12-02 · Iron Tomb command trace

The Iron Tomb Warrens failure on the V4 PM4 observer joins both writes to the
same live PS shader resource table at guest address `0x37f6d4400`. The
observer matched the first producer and failing draw to graphics submission
319366, and the overwriting producer to 319368, through each copied command
buffer's address and length. The original and copied command fingerprints
matched within each submission. The descriptor of interest is four dwords at
table offset `0x40`.

| Event | Submission | Operation | CE / DE | Descriptor words at `+0x40` |
| ---: | ---: | --- | --- | --- |
| 320107782 | 319366 | CE dump, 96 bytes from constant RAM `0x300c` | 38323085 / 38323075 | `c388b1e0 00100002 0000000e 20077fac` |
| 320107783 | 319366 | CE increment | 38323086 / 38323075 | |
| 320107857 | 319368 | CE dump, 144 bytes from the same constant RAM offset | 38323088 / 38323084 | `00000030 00f00000 0a503f80 00000000` |
| 320107858 | 319368 | CE increment | 38323089 / 38323084 | |
| 320107859 | 319366 | DE starts the paired DCB | 38323089 / 38323084 | |
| 320107872 | 319366 | DE wait for CE | 38323089 / 38323085 | |
| 320107873 | 319366 | DE draw, PS program `0x2eca4e300` | 38323089 / 38323085 | `00000030 00f00000 0a503f80 00000000` |

The draw's counter wait passed with four outstanding CE increments. The same
draw read the later sampler words as a buffer descriptor and reached the
existing Vulkan range assertion. The shader loads and their live outputs are
documented in [the native GCN dataflow record](roi-renderer-srt-gcn-dataflow.md).

## Scheduler change

[`ce-de-constant-publication.patch`](../../patches/shadps4/ce-de-constant-publication.patch)
applies to shadPS4 v0.21.0 at `11557f2eb60b3b00712c8887c30852de7615d6df`.
On a graphics dispatch turn, Liverpool tries the draw-engine FIFO first.
The global constant-engine FIFO advances when that draw coroutine yields or
when the draw queue is empty. A CE increment gives the draw engine a turn
before the next constant upload, including increments at the end of a nested
constant buffer. Counter lifetime and predicates, FIFO order, compute turns,
resource binding and the range assertion follow the existing code paths.

This ordering keeps subsequent uploads from passing a runnable earlier draw
and allows a blocked draw to receive a later submission's CE publication. A
guest wait on other state also yields to the CE, since a later dump can supply
the awaited value. This is a cooperative scheduling policy for the software
command processor. AMD documents independent CE and DE streams, the shared
counter protocol, and the relative wait threshold. The upstream global FIFO
change established cross-submission scheduling. [AMD PM4 documentation,
sections 1.3 and 2.3](https://docs.amd.com/api/khub/documents/4PO~rq7sSJAnJnJ8mFQ3HQ/content)
· [shadPS4 PR 5446](https://github.com/shadps4-emu/shadPS4/pull/5446)

## Deterministic controls

The [PM4 fixture](../../tools/ps4/renderer_ce_de_controls.cpp) runs the real
Liverpool worker thread, graphics and compute queues, CE and DE handlers,
and nested indirect buffers. It queues a complete batch behind a semaphore
and reads the shader resource table and live counters at the actual
`DrawIndexAuto` dispatch, with the rasterizer absent. Both builds ran every
case with command buffer copying disabled and enabled. The descriptor values
in the fixture are synthetic.

| Control | Baseline | Candidate |
| --- | --- | --- |
| Two paired submits reuse one ring slot behind a DCB-only prefix | Both draws read the later sampler | First draw reads the buffer, second reads the sampler |
| Nested CE buffer ends with its publication and the parent reuses the slot | Both draws read the later sampler | First draw reads the buffer, second reads the sampler |
| DCB-only wait has producers in two later CCB-only submissions | First draw receives the staged and dumped descriptor | Same |
| CE relative wait threshold 1 | Draws advance with CE/DE `1/0` then `2/1` | Same |
| Relative wait threshold 0 with DE already ahead and GPU idle between submits | Later DCB-only draw observes CE/DE `2/1` | Same |
| DE memory wait on a CE dump with no counter publication | Draw receives the descriptor with CE/DE `0/0` | Same |
| ASC memory write releases a DE wait while CE is active | Draw receives the descriptor, ASC ring read pointer advances | Same |

The 28 checks passed with the
[relink runner](../../tools/ps4/README.md#check-constant-engine-publication-order).
The two ring reuse controls changed from CE/DE `2/0` and `2/1` on baseline
to `1/0` and `2/1` on the candidate. The full output SHA-256 is
`6687809494d6c8790222e86813d280d3d0ef8adb63a97e8f28e432c37498868e`.
The patch applies with `git apply --check --whitespace=error`.

## Native build provenance

Two private Linux binaries were built on epyc2 by recompiling the Liverpool
translation unit and relinking existing objects. The observed build retains
the V4 PM4 probes. The lean build uses the accepted copy-buffer and volume
bounds recipe.

| Build | SHA-256 |
| --- | --- |
| `shadps4.volume-bounds.ce-de-scheduler-observer` | `00554739b2d88f0f1c1bfabf43aa7bac141fa3235ec54a5038259e4ab9f66617` |
| `shadps4.volume-bounds.ce-de-scheduler` | `1986b7d63f62e7c164b83bec50465995fba6f9a452d71ee860ff40c77fd72f9a` |

The candidate entered the Iron Tomb comparison from the ordinary Director
launch with the prior activity state. The CPU controls establish the ordering
change and preserved waits. Gameplay completion and native renderer validation
are recorded with their activity trials.
