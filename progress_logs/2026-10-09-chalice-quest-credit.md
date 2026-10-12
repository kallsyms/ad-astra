# October 9, 2026: At the Gates objective credit

Independent review accepted the shared quest-start helper and disclosed
39320/stage400 disposable starting state. Native Director335 visibility and
ordinary launch were subsequently observed on the gameplay owner's unchanged
7ea build; see the separate
`captures/ps3/analysis/20261009-chalice-starting-state/` receipts. This starting
state is not retail-earned progression or strike completion.

The quest-credit audit found that `StrikeQuestCreditByName` had no Blighted
Chalice binding, and the mission emitted only activity completion. The installed
39320 item points to objective `b3d4c628`, target1. The official public manifest
describes Malok defeat and names the objective
`d15.spring.quests.kingpin_intro0.kill_malok.kill_malok`; the At the Gates guide
lists strike completion followed by a separate Return to Variks step.

The new generic `chalice.complete` policy covers the four installed aliases,
requires persisted completed state and uses the existing owned-item/outbox/receipt
path. The script emits it only inside the existing earned shrine gate and current
bound Malok death transition. No terminal classifier, retirement rule, questline
stage, reward or successor policy changed. Tests exercise current completion and
duplicates, real registrations, owned objective credit, wrong activity/owner,
unfinished state, missing outbox and empty-decision retries. Old production policy
and script controls fail the unchanged positive tests independently.

The exact eight-leaf overlay and independent binding are frozen under
`captures/ps3/analysis/20261009-chalice-quest-credit/`. It layers reviewed
production1758 only, with no isolated diagnostics or working-tree scoop. The
validation/build receipts document source40aec2be/overlay6fffd576 and the source
checks. No emulator controls or active database changes were performed in this
audit. Native Malok defeat, quest credit and reward acceptance remain separate.
