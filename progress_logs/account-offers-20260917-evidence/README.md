# Account offer source review, 2026-09-17

Read-only review of the 1.24 client corrects the prior local-only source claim.
No emulator control, patches or live DB changes were used. `static.json`
contains compact disassembly observations and the ELF hash, not game binaries.

## Backing resource

`002a8080` obtains the result of `002af608` and passes it to the context setter
`00c34e9c`. The setter stores this pointer at context+8; the context singleton
is `01ab6250`. `002af608` obtains the current account key with `002af374` and
passes it to `002aeec8`. That function calls resource manager `0047c1a0`, then
`0047e3cc` with parent4/type0 and the account key. The type helper `0007ddb0`
returns zero. This is a keyed resource lookup, not platform-offer enumeration.

Mapping case3 in `00c5b068` obtains the package's source mapping through
vtable+140 and copies decoded account bytes from +4f80 to mapped runtime slots.
This is the 253-entry mapped prefix of the256-entry BAP account root14.1 array.
`00c5be74` accepts only decoded signed byte2 as Boolean true.

Schema808047d8 at011761a4 has capacity256 and type3 element descriptor at
011761c4: presence bit, width2, bias1. The byte decoder at00e44910 reads the
width, subtracts bias and stores one byte. Thus packed0/1/2/3 decode to
-1/0/1/2. Raw2=false and raw3=true agree with captures and live older status
observations. Raw0 is not established as a legal unknown default. Commit
289b9af omits unowned/absent offer state and requires a complete trusted first
baseline; it does not guess a replacement unknown enum.

## Timestamp limits

Account root14.0 is an optional64-bit timestamp, stored at +4f78 immediately
before offer bytes+4f80. The source merge and final Boolean check do not inspect
that timestamp. Static displacement searches found no direct64-bit load from
+4f78. Several textual matches were unrelated absolute constants or other
objects; this search cannot exclude indexed or generic subobject accesses.
The nearby context refresh-time calculation (`00c34f18`) inspects selected
character timed flags around +6800, not the account offer timestamp.

Therefore the identified unlock source consumes server-decoded offer statuses
without a timestamp gate in that path. There is no established global claim
that timestamp presence is unnecessary, nor an inferred refresh/expiry policy.
Root's exact-field14 live trial included the captured timestamp and still had
grey Earth nodes; this was reported by the trial owner, not observed here.
The offers are a real server-owned source but are not proved sufficient for
Director eligibility.

## Account field15

The adjacent predicate `00c38cb4` obtains the account pointer through context
virtual+4 and reads signed byte+5080. It returns false for decoded0/1 and true
for other values. One direct callsite was found at007ee7b0, in the function
whose prologue is007ee47c. The caller stores the result at its object+161d,
alongside a separate predicate at+161c, and conditionally invokes007edb4c with
argument0x6e. No reliable semantic name or Director association is established.

A temporary read-only Go test using `LoadNamedResourceFixture` and the strict
`schemaFieldSpans` confirmed the native account field15 in both tower June08
frame118 and guardian bootstrap374 is present at bits115138..115142 with
three-bit packed value1, hence decoded0. This is the predicate's false case,
not evidence of a native enable flag missing from current projection. The
ordinary Python decoder currently loses alignment earlier in this full account
body; its later absent-field output must not substitute for the strict span
result. The temporary test was removed after passing; native fixture hashes
and provenance are retained in `demo_account_offers.json`.

Existing Ghidra project comments incorrectly label case3 selected-character,
and some decompiles stop at misclassified prologue helpers. This review uses
instruction-level evidence instead of inheriting those annotations. Old dated
progress logs remain untouched; current notes are corrected.
