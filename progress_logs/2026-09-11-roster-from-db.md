# 2026-09-11 — Database character selector

The user identified an incorrect captured Warlock card in the intro selector.
Inspection confirmed every legacy roster branch chose a raw generated0x00ce
fixture; projectGeneratedFixturePayload did not project DB membership. The
Guardian override added in the prior task repeated that mistake.

Decoded the embedded resource framing rather than editing captured membership
in place. Hardware frame366 from
`captures/ps3/analysis/guardian-intro/reassembled-through-first-weapon.jsonl`
contains a type3 account parent at bit53, with account child a2ac2c74 and two
7d473c17 character children. Account schema80801951 fully decodes its count and
keys. Card80801954 has a mapped key, race/gender/class and level/light prefix.
Replaced all production0x00ce dispatch with typed serialization from stored
account/character values. Removed obsolete create/Warlock/Venus fixture choices.
The fixture loaders remain for reference tests. Database errors fail closed.

Live run roster-db-a used a fresh guardian-intro DB and the headless custom
RPCS3 on a7950x. The selector showed only the level1 Exo male Titan, light0,
and a create slot. No Warlock. The preview model is absent: this seed has no
DB appearance specification or starter armor rows. Those opaque roster blocks
are omitted explicitly, not borrowed from the capture. DB equipment/appearance
preview projection remains future work, separately from roster membership.

Executable provenance is unchanged:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No guest patches or memory modifications were used for these selector checks.


Run roster-db-b added independent Hunter/Warlock runtime keys to a copy of the
isolated DB. The generated0x00ce had three cards, but the selector retained only
Titan. The later bootstrap b5df2907 account snapshot overwrote membership with
the capture's two keys. Added central outgoing resource projection of the
explicit 808018c7.1 vector. It preserves all bits after the vector and never
reuses a captured member list. Regression tests verify this tail preservation.

Run roster-db-c then displayed all three DB classes/races/genders/levels, but
light stayed0 despite DB values42/300. Read-only ELF schema analysis identified
80801855.12's sixteen cached stat pairs; IDs 0 and 2 are the duplicated light
values at the previously documented row+734/+73c. The general decoder had
misread fixed s16 arrays808045c4/8080599a as single values. Added bounded
presence-array support: the captured Titan card now decodes through16027 bits
with five padding bits. Synthesized the two cached light stats from the DB;
run roster-db-d is the visual retest. No guest-memory mutations were used.


Final live validation: run roster-db-d shows Hunter/Awoken/Female17/light42,
Titan/Exo/Male1/light0, and Warlock/Human/Male40/light300. The selected Hunter
summary also shows42. Both the0x00ce roster and later account snapshot enumerate
only the three database keys, including the new Hunter/Warlock keys. Parent
independently reviewed the screenshot rather than relying only on OCR.

Run roster-db-e used seed none. It went directly to Choose Your Class, with
zero stored characters after observation. The121-byte generated response has
an account child with an empty member vector and no character children.
Screenshots and small wire evidence are saved under
`captures/rpcs3/analysis/20260911-db-roster/`.

Validation: go test ./... passed after the final light-stat implementation;
two new Python schema-array tests passed. Tests now verify actual roster
membership rather than equality to old replay payloads; they also prove the
account snapshot tail survives membership rewriting unchanged. The final
change does not synthesize selected-character inventory or0x00cd summaries.
Appearance/loadout previews are deliberately omitted and remain a visible
limitation. Stopped owned emulator and server after validation; no user state
or unrelated prior changes were reverted.
