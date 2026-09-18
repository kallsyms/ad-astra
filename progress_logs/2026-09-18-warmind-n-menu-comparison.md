# Warmind N menu comparison — September 18, 2026

Read-only comparison of owner-supplied M/N traces. M used1043127; N used clean
canonical68d5d3b. The same trial DB was retained. No profile, client, or server
state was changed by this audit.

The startup server transcript does **not** show a missing response or changed
account projection before the observed N menu stall:

- Initial S7b frame14 is byte-identical across M/N:9599 bytes, including its
  single9558-byte account child (SHA256 prefix56dce9b2c7).
- Every server response through frame18 is identical except two bytes in the
  frame9 profile-gate response's changing time data. Server frame18 acknowledges
  client identity/capability C15 with00c8 in both runs.
- M's C15 is622 bytes; N's is620. Both valid protobuf envelopes have fields1,2,3
  as length-delimited blobs. M lengths are302/10/302; N301/10/301. No identity
  blob or authentication content is retained here. The handler simply returns
  status00c8 and is unchanged between the builds.
- M sends main C0a generated token01f8 (select character), frame21, at
  1789718083.743253:9.999s after C15. It then receives S7b and matching C0b.
- N sends C15 at1789722253.096528, receives its status at1789722253.096680,
  and has sent no01f8 request through frame106 at1789722476.062070. Its intervening
  traffic consists of acknowledged transport keepalives.

Thus the observed divergence precedes a character-selection request. This is
not evidence that the canonical server failed to answer that request, nor
proof of why the client menu waits. A current screenshot/menu-state check by
the owning agent is appropriate; the trace does not justify altering stored
account flags, inventory, or identity.

The relevant `server.go` difference is an experimental initializer configuration
field, with no dispatch change. Account-offer absence semantics differ between
builds, but the actual initial account payload is identical in this trial.

Evidence was compared directly from owner-local live-m.jsonl/live-n.jsonl;
these live tails remain private run data. This note preserves the minimal
non-secret packet receipt rather than copying authentication envelopes or full
traces. No ELF analysis or client patches were used for this finding.
