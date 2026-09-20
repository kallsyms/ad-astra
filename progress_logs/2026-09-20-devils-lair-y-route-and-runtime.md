# Y: complete Refinery and Walker, Lair stream remains pending

Installed server8e4a393; the same headless custom RPCS3 process2112266 used
LLVM PPU/SPU. Patch provenance remains
`patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

Y completed the full Refinery with82kills/7primary/0precision/0deaths.
Actual controller supers and rifles cleared every required fresh subgroup.
See the normalized `devils-lair-20260918-evidence/refinery-y-full-clear.json`.
The ten-hop exit passed127.294s. Ordinary corridor travel admitted Blast16;
the new measured Blast-entry route records those positions but is not yet
replay-verified. All seven Blast-approach hops passed78.940s.

The newly recorded Walker open-floor landing passed12.312s, and again12.616s.
Supers followed by rockets and further supers killed the Walker. The server
opened exit22 and advanced reach_lair, without an ordinarykill incident for
the boss itself:82/7/0/0 remained. See `devils-lair-20260918-evidence/walker-y-clear.json`.
An aim helper stopped when the same Walker owner changed entityflags9d020 to
9d030 after a rocket; a fresh read later resolved the original9d020 layout.
No lifecycle guard was loosened or NPC memory written.

The lower exit hop passed12.613s. The first nine Lair approach hops passed;
upper-catwalk-turn then stopped because its four-second normal turn did not
quite attain the requested heading. After reviewing the actual pose, a normal
South turn/walk4 reached(-11.3214,-337.9815,19.1496). East movement2.5 reached
(-5.1261,-338.2125,18.1265), with clientCurrent168 and the visible Lair title.
The final four same-bubble hops independently passed44.574s. Normal movement
through the upper opening reached(-3.65866,-373.85614,23.10805).
The route now prealigns South and includes the missing eastward strafe; that
combined boundary revision still requires replay verification.

Lair sent44 expected initializers but every new resource remained pending,
with no local sensed reports and mission stillreach_lair/Blast epoch2.
A subsequent audit isolated its missing stream-start bit compared with the
working Blast; implementation/testing is separate from this route record.
No guard/boss completion or Lair checkpoint proof is claimed.

Local disk exhaustion interrupted a screenshot and the trace mirror during
Walker combat. Completed evidence was copied to a3950x, every file's SHA256
verified before local deletion, and the full remote trace remirrored. No server
or client disconnect resulted. The trial ended by stopping owned RPCS3 and
backing up its SQLite database before the next corrected-server trial.
