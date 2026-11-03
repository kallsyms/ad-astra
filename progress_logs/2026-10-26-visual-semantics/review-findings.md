# Findings from the visual semantics audit

October 26, 2026. This is an interim findings list, not a claim that the audit is
complete. Per-case evidence and limits remain in the domain receipts and
`inventory/root-result-reviews.jsonl`.

## Names and comments corrected

- Helmet preference value 1 is labelled **Off in Non-Combat Zones** by the
  native settings UI. `HelmetHideInSocial` was renamed `HelmetOffInNonCombat`;
  its wire value is unchanged. The controlled roster comparison verifies
  bare head / helmet / bare head, not every world context.
- Squad desired counts are allocation quotas. Lowering a quota did not retire
  existing living actors in the qualified encounter; a new allocation generation
  did. Retirement is not death or kill credit.
- Item base level, required equip level and quality are distinct inputs.
  Controlled native tooltips and equip behavior support the clarified comments.
  Stored `PowerLevel` still has origin-dependent meanings and has not been
  globally renamed or reinterpreted.
- Legacy stored destination preferences no longer control native orbit
  backgrounds or destination unlocks through the current projector. The stale
  comments and API explanations were corrected following consumer review.
- Native request `0x0192` is broader than reward packages. Its shared type,
  parser and token now use `UseItem`, and `PackageKey` is now `ItemKey`.
  Controlled weapon dismantling and the rejected material-discard request
  establish that broader request identity. The naming-only change preserves
  all dispatch behavior and passes the existing parser, bounty and dismantle
  checks; see `equipment/0192-rename-provenance.json`.
- The announcement illustration called `BlueFlame` is orange in the native
  client. The constant now uses the shape-based name
  `announcementTemplateFlameFistWrench`, preserving its dialog ID. Independently
  controlled title/body trials held this template fixed; the illustration's
  identity is an observation, not a template-selection contrast.
- Timer documentation now states the sampled elapsed reference explicitly.
  The client clamps the accumulated elapsed value, then subtracts its difference
  from the stored elapsed reference from `RemainingTicks`. Separate minimum,
  maximum and elapsed-reference controls confirm this distinction. A stored
  elapsed value does not simply subtract from the displayed countdown.

## Separate behavioral gaps

- Native **Discard** for the prepared Weapon Parts stack returns a generated
  failure and leaves inventory unchanged. Source review agrees: in
  `v2/internal/bap/bounties.go`, the observed count of two is rejected by the
  initial count-one requirement. For count one, request `0x0192` dispatches
  weapon definitions to dismantling and otherwise attempts a bounty claim.
  There is no general material-discard branch. This does not invalidate the independently verified
  material stack-count display. The equipment worker retains the action trace;
  no feature change is included in this naming audit.
- Native R3 **Unlock** emits request `0x0196`, which currently falls through
  `Session.handleGenerated` to a generic successful completion without applying
  an item-lock mutation. The worker observed the item remaining locked. This
  is separate from the accepted visual comparison of lock state published from
  the existing mutation helper; the native input route is still unsupported.

## Fixture prerequisites under review

- Equipment possession and native category discovery are separate inputs. The
  shader drawer is now verified with a reversible control at fixed level 20:
  source 609 projects native values 3 → 1 → 3, making the drawer available,
  locked, then available again. Only that history bit changes in the full
  selected-character body, which restores exactly. This does not establish
  every discovery bucket or history value.
- Chatterwhite's native menu requires level 20 despite the prepared item's
  saved `RequiredLevel` of zero. This exposes a separate intrinsic prerequisite.
  Whether the public API can bypass that requirement remains a potential policy
  gap; no such mutation has been tested or fixed in this audit.

- A prepared Hunter's primary discovery flag now has a complete reversible
  result: source 615 changes 1 → 3 → 1, unlocking the slot and permitting the
  preview avatar to render, then reversing both observations. All other selected
  state bytes are held. This is a category prerequisite with a downstream screen
  effect, not an independent rendering control.

## Claims still unresolved

- Six common squad-clear calls and two inline Warmind predicates consume raw
  alert-state transitions as encounter-local clearance policy. Their adapters
  do not translate that byte into a death/population enum. Historical captures
  support these particular routes, but the native alert producer includes
  aggregation and hysteresis, and a recorded kill without an alert transition
  rules out a universal depletion meaning. Ownership and generation checks do
  not establish that meaning. See the [bounded caller audit](actors/legacy-alert-clear-audit.md).
  No mission policy was changed or newly validated by this field audit.
- Native ship equip changes the selected/world ship fields and the named Preview,
  but the measured Orbit model retained the previous ship until actual character
  reselection. Arcadia → Kestrel → Arcadia is visually qualified under that same
  refresh condition, with inventory held across each reselection. The source
  republishes a full roster card there; the internal cause of the immediate
  Orbit discrepancy remains unresolved. No cache or serving fix is claimed.
- Native shader selection visibly changes the armor palette and restores it
  when Default Shader is selected. Separate per-instance dye updates have not
  produced a clear response in the character menu, even with the native bytes
  confirmed. Shader selection does not independently validate those dye fields
  or establish which rendering context consumes them.
- The world timestamp has a concrete native consumer: it adds elapsed
  simulation seconds to estimate absolute server time. An immediate caller
  normalizes that time by an unspecified period. Neither establishes a daylight
  binding; hot Tower updates have not qualified a visible effect, and constructor
  use remains open. See the [native clock proof](environment/native-server-time-reader/consumer-proof.md).
- Native timer display and extrapolation results do not automatically validate
  the mission policy deciding when the timer starts, expires, pauses or resets.
- Client membership revision increments during Tower travel are supporting
  observations, not proof of the revision's precise acknowledgement semantics.
- Intermittent emulator rendering artifacts and stalled UI lifetimes invalidate
  affected visual comparisons. Failed or insensitive controls remain explicitly
  inconclusive rather than being counted as successful name verification.

## Native talent step state and unsupported switching

Two independently decoded hardware Striker `0322` operations clear the previous
same-set node byte and set the requested alternative. This supports native step
state, rather than durable alternative purchase history. The observed sets are
25/27 and 8/22; they do not establish grenade-switch behavior. Root 187's separate
Pulse editor effect retains its possibly inconsistent both-nonzero fixture limit.
See the [source review](equipment/talent-nodes-source-root-review002.json).

The current ordinary subclass route rejects `SwitchOnly` after the supported
relic branch. Its `0321` path can also retain a nonzero sibling when activating
an alternative. The first is an explicit support gap; the second is a source
policy risk requiring a separate operation-contract review. The approved change
clarifies the model comment and current notes only. No switching or purchase
behavior changed. Exact code paths and independent retail packet evidence are
in the [policy findings](equipment/re-talent-nodes-001/same-set-policy-review002.json).
