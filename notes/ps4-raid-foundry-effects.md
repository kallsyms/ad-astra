# Orbis Foundry effect and interaction source

The build-56578 beacon source separates fragment stacks, the charged state and
timer expiry. Source facts below do not attribute a consumed beacon to a player
or establish a completed deposit. Raw packages remain private.

Beacon `8179eea1` component `8179eeea` selects pattern `8179ef1f`. Its criteria
use `beacon_used == 0`, the attached `buff_fragment` identifier `34cbebfd`,
`fragment_stacks < 4`, and an inverted `charge_buff` identifier `22ea417b`.
These names independently hash with FNV1 to the installed operands. The native
`233a` criterion matches an attached identifier through `003f2330`/`00353f60`;
it does not test a separate active-state Boolean. Generic criterion consumer
`00117770` implements the source inversion flag.

Fragment entity `8179ef6e` owns integer property `8179f00d`. Native setter
`003e74c0` checks its inclusive range `[4,4]` and dispatches `8179f0bd` when the
property changes into that range. This pattern attaches entity `8179f18a` with
`charge_buff` effect `8179f1e3` and removes `buff_fragment`. The charged effect
has a constant999-second lifetime expression, while its entity separately owns
the same authored15-second countdown `8179f010`. Those are different lifetimes.

Countdown expiry `8179f0be` attaches entity `8179f18d`, whose effect `8179f1f4`
is **`charge_buff_flag` / `e2fbb5ec`**. It does not create the charged state.
Native action `2906` dispatches identifier-addressed local events; adapter
`80aacb9d` routes them to `255d` method13, native `005ce7b0`. A matching receiver
removes its attached group when its definition flag bit1 is clear. This cleanup
event itself is not a BAP incident.

Actual station entity `8179ee80` owns interactable `8179ee99`. Its positive
criterion is `233a` / `22ea417b` at file offset `0x744`. Inherited runtime
`2bb9` method9, native `003c5550`, passes the candidate player and source owner
to that group at definition+`130`. A failed criterion disables eligibility;
generic input flag `0x10` skips the criterion. The owner-qualified Guardian
definition `80b1a06f`/`8080249f` instantiates runtime `808025c8`, whose registered
update `006b3aa0` calls selector `006b4140`. That selector passes flags0 through
the typed interface dispatcher `00bf06d0`, retaining the criterion. Distinct
helper callers deliberately use flags`0x3f`. Actual activation `003ec510`
separately checks authority,
cooldown and use count; it does not repeat the criterion. The accepted pattern
`8179eeef` removes `22ea417b`, then emits named action `06fbb745`. Its transport,
player identity and distinct physical station membership require their own
evidence before any deposit credit.

The installed charge-detonation holder `9248431d:24:77`, config `8179ee73`,
attaches entity `8179ee96`. Its event `8179eedf` uses kind24 action `80802402`
and real damage resource `8179eeed` / named `damage_impulse` metadata `80aacba2`.
Native handler `00516160` constructs and applies authored damage through
`004ffd80` and `004f3420`. The expiry flag's separate lifetime expression is
constant−1. Matching an old attached flag must not authorize a new pickup.

An IncludeEffect(expiry flag) filter on F33:88 plus this actual F24:77 holder
is a plausible reconstructed policy to test native punishment. The original
filter assignment and its activation have not been recovered. It must retain
ordinary current-body/phase/wipe withdrawal and stay separate from beacon or
station credit. A timer reaching zero while the player remains alive cannot
establish intended expiry behavior in the incomplete projection.

Durable source and bounded native instructions are in
[version3](../progress_logs/ps4-port/roi-raid-foundry-attached-source-v3.json.gz)
and [station version4](../progress_logs/ps4-port/roi-raid-foundry-attached-source-v4.json.gz).
[Eight mutation controls](../progress_logs/ps4-port/roi-raid-foundry-attached-validation.json.gz)
reject changed stack bounds, charged/expiry identities, lifetime, timer target
and station criterion. Reproduce with
`tools/ps4/roi_raid_foundry_attached_contract.py`; its flags and private inputs
are documented in `tools/README.md`.
The [punishment extension](../progress_logs/ps4-port/roi-raid-foundry-attached-source-v5.json.gz)
and [eleven-control validation](../progress_logs/ps4-port/roi-raid-foundry-punishment-validation.json.gz)
preserve its dependency and explicit reconstruction boundary.
The [Guardian query extension](../progress_logs/ps4-port/roi-raid-foundry-attached-source-v7.json.gz)
and [three source/capture controls](../progress_logs/ps4-port/roi-raid-foundry-guardian-query-validation.json)
preserve the non-bypass source path. Native four-stack use and15s punishment
remain separate acceptance boundaries; source qualification supplies no deposit.
