"""Create one private cold roster leaf patch; never edit the production tree."""
import argparse
import difflib
import hashlib
import json
from pathlib import Path

ORIGINAL_SHA = "9a92416b983fb2a8b60cfae77a29edbb44f29d6cc9a239d29ec3f2e9e98d8c22"
HELPER = r'''

// Private cold-only diagnostic input, sampled once before any session starts.
// No request, HTTP endpoint, live file or database mutation changes this value.
var privateP3FractionalPhase205 = os.Getenv("D1_PRIVATE_P3_FRACTIONAL205_PHASE")

func privateP3Fractional205(c db.Character, appearance []byte) (float32, error) {
	baseline := float32(c.Level)
	if c.ID != "titan-light8" {
		return baseline, nil
	}
	if c.AccountID != "local-account" || c.RuntimeKeyHex != "200000000ef35ec8" ||
		c.Class != "titan" || c.Race != "exo" || c.Gender != "masculine" ||
		c.Level != 20 || c.Light != 1 || c.Power != 1 ||
		fmt.Sprintf("%x", appearance) != "823c828082882b884587d988587fff7fff7fff7fff7fff8810811c9dc540" {
		return 0, fmt.Errorf("private P3 fractional205 held identity/profile differs")
	}
	switch privateP3FractionalPhase205 {
	case "A", "A2":
		return baseline, nil
	case "B":
		return 17.25, nil
	default:
		return 0, fmt.Errorf("private P3 fractional205 requires fixed cold phase A/B/A2")
	}
}
'''


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    raw = args.source.read_bytes()
    assert hashlib.sha256(raw).hexdigest() == ORIGINAL_SHA
    text = raw.decode()
    anchor = "\tfor _, value := range []float32{float32(c.Level), characterEffectiveRank(float32(c.Level), c.Light), float32(c.Light)} {"
    replacement = '''\tfractional, err := privateP3Fractional205(c, appearance)
\tif err != nil {
\t\treturn nil, err
\t}
\tfor _, value := range []float32{fractional, characterEffectiveRank(float32(c.Level), c.Light), float32(c.Light)} {'''
    assert text.count(anchor) == 1 and text.count('\t"math"\n') == 1
    text = text.replace('\t"math"\n', '\t"math"\n\t"os"\n').replace(anchor, replacement) + HELPER
    assert not args.output.exists()
    args.output.write_text(text)
    args.output.with_suffix(".diff").write_text("".join(difflib.unified_diff(
        raw.decode().splitlines(True), text.splitlines(True),
        fromfile="production/roster.go", tofile="private205/roster.go")))
    print(json.dumps({"original_sha256": ORIGINAL_SHA,
                      "private_sha256": hashlib.sha256(args.output.read_bytes()).hexdigest()}))


if __name__ == "__main__":
    main()
