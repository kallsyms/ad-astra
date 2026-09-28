# Shared admission differential evidence

This bounded correction is not packet parity or gameplay acceptance.

`comparison.json` retains before/after direct admission results from five
independent retail runs and the first two S05 packets from four actual-dispatch
audits. Sources, join identities/tokens, initial and acquisition frame numbers,
typed scoreboards, raw record data, optional-map fields, strict differences and
full remote audit hashes are included. May28's full Guardian capture and its
earlier extracts count as one run. July30 is now part of the validation corpus;
it was previously held out. Source hashes for the four Guardian runs remain in
the neighboring `20260927-offline-guardian-audit/corpus.json`.

Across all five runs, the first S05 starts the stream, initializes count, has no
owners, and publishes a reset scoreboard for the admitted character. The common
generator previously sent no records and no stream start. It now sends the owned
scoreboard and starts the stream. Acquisition omits count as observed in all five.
Auxiliary world admissions start an empty stream; they do not own the scoreboard.

The generated initial board is1565bits; retail is1662bits. All decoded fields
agree except omitted `Unknown4460`. Its optional u64 equals C03's service token
in every run, but its required signed scalar is0 in Guardian and12 in Tower;
Tower's next41bit delta sets13 while omitting the token. The descriptor artifact
proves the required/optional shape, not the counter's semantics. No captured
scalar or guessed clock policy was introduced. Initial sequence remains1 versus
retail10/11 because the original service/bootstrap epoch is not reconstructed.

Four frozen real-handler reruns accept1200 inputs each from May/July and20 each
from the two opening variations. They all still first diverge in response kind
at ordinal8 (retail S01, generated membership S0b). Host metadata, global inputs,
third-S05 scene composition, sparse-versus-retained encounter publication and
departure remain outside this bounded correction. Shared Tower guest admission
uses a separate earlier dispatch path and has not received this correction.
The five compared boards also do not establish cinematic-only cardinalities:
July30 City connection2's first board is243bits. The shared defaults reused by
this correction require a separate City admission audit.

`scoreboard-descriptors.json` records read-only native schema roots, field
descriptors, ELF hash and tracked patch-manifest provenance. Next RE:
808008d0/root011fe8b8+4460 embeds8080055b/root011f021c, required biased signed32+00
and optional u64+08. Find its native constructor/default and application
consumer before generating the required scalar or subsequent41bit deltas.

Bulk streams, exact source archives and before/after JSON remain in the owned
a3950x workspace; commands and hashes are in
`progress_logs/2026-09-27-offline-admission-parity.md`. No runtime was started.
