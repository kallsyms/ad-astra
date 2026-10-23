# Music bank ownership qualification — October22

The Fist worker found that the music-tree verifier joined every controller with
an equal Switch group/value against the inspected bank. The intro controller
therefore appeared among Bonzo music paths despite directly referencing a
different descriptor and bank. The [independent reproducer](../fist-of-crota/cross-bank-join-repro.json)
pins the original source IDs, payload hashes and command.

Report format2 makes the qualification explicit. The verifier now requires a reached controller audio descriptor and matching
bank payload SHA256 for `controller_choice_joins`. Same-Switch candidates lacking
that proof remain in `unscoped_controller_choice_candidates`, with other known
bank references and unresolved descriptors recorded. This retains possible
global influence without attributing direct playback ownership. Event-to-tree
reachability, audible playback and server trigger timing remain separate claims.

Root ran the immutable intake tool and corrected tool against the same original
Fist bundle, bank and corrected wwiser XML. The original four joins become three
qualified Bonzo joins plus one unscoped intro candidate. Tree topology, music
objects, events/actions and source hashes remain identical. The raw outputs are
on a3950x in `/tmp/d1-story-av-20261022/shared-bank-join-review/`.

Focused Python validation passes15 tests across music semantics and audio bundle
export. New behavioral controls cover identical Switch values in different banks,
missing descriptor evidence and a matching bank tag with a different payload hash.
No gameplay or audible-native validation is claimed. Prior reports are historical
artifacts and were not rewritten; workers independently qualify their current
conclusions against descriptor/bank provenance.
