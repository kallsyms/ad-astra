#!/usr/bin/env python3
"""Independent private selected/world cached-fraction fixture; no serving edits."""
import difflib
import hashlib
import json
import shutil
import subprocess
from pathlib import Path


BASE = Path("/tmp/d1-visual-semantics-20261026/helmet-check-source")
PARENT = Path("/tmp/d1-visual-semantics-20261026/identity-roster-rank-overlay")
OUTPUT = Path("/tmp/d1-visual-semantics-20261026/identity-fraction-overlay")

PRIVATE_READER = r'''

// Only this private experiment copy reads the owned fraction fixture file.
// Ordinary C01f8 reload supplies the existing selected/world resource paths.
func privateIdentityDisplayFraction(c db.Character, progress [][3]int32, scope string, original *float32) *float32 {
	data, err := os.ReadFile("/run/experiment/display-fraction.json")
	if os.IsNotExist(err) {
		return original
	}
	if err != nil {
		panic(fmt.Errorf("private fraction fixture read: %w", err))
	}
	var request struct {
		AccountID    string  `json:"account_id"`
		CharacterKey string  `json:"character_key"`
		Scope        string  `json:"scope"`
		Value        float32 `json:"value"`
	}
	if err := json.Unmarshal(data, &request); err != nil {
		panic(fmt.Errorf("private fraction fixture decode: %w", err))
	}
	if request.AccountID != "local-account" || request.CharacterKey != "200000000ef35ec8" ||
		(request.Scope != "selected" && request.Scope != "world") ||
		math.IsNaN(float64(request.Value)) || math.IsInf(float64(request.Value), 0) ||
		request.Value < 0 || request.Value > 1 {
		panic("private fraction fixture request guard")
	}
	if c.ID != "titan-light8" || request.Scope != scope {
		return original
	}
	if c.AccountID != request.AccountID || c.RuntimeKeyHex != request.CharacterKey ||
		c.Class != "titan" || c.Race != "exo" || c.Gender != "masculine" ||
		c.Level != 2 || c.Light != 8 || c.Power != 8 || len(progress) <= 5 ||
		progress[5] != [3]int32{3210, 0, 0} {
		panic("private fraction fixture target/held-level/XP guard")
	}
	appearance, err := db.CharacterAppearance(c.AppearanceJSON)
	if err != nil || fmt.Sprintf("%x", appearance) != "823c828082882b884587d988587fff7fff7fff7fff7fff8810811c9dc540" {
		panic("private fraction fixture exact appearance guard")
	}
	return &request.Value
}
'''


def main():
    OUTPUT.mkdir(exist_ok=False)
    previous = json.loads((PARENT / "overlay.json").read_text())["Replace"]
    replacements = {}
    for original, private in previous.items():
        target = OUTPUT / Path(private).name
        shutil.copyfile(private, target)
        replacements[original] = str(target)
    original = BASE / "v2/internal/bap/stored_metadata.go"
    text = original.read_text()
    edits = {
        '\t"fmt"\n': '\t"encoding/json"\n\t"fmt"\n\t"os"\n',
        'writeStoredDisplay(w, c, progress, items)': 'writeStoredDisplay(w, c, progress, items, "selected")',
        'func writeStoredDisplay(w *SchemaBitWriter, c db.Character, progress [][3]int32, items []db.Item) {':
            'func writeStoredDisplay(w *SchemaBitWriter, c db.Character, progress [][3]int32, items []db.Item, scope string) {',
        'display := storedCharacterDisplay(c, progress, items)':
            'display := storedCharacterDisplay(c, progress, items)\n\tdisplay.LevelFraction = privateIdentityDisplayFraction(c, progress, scope, display.LevelFraction)',
        'writeStoredDisplay(&w, c, progress, items)': 'writeStoredDisplay(&w, c, progress, items, "world")',
    }
    for before, after in edits.items():
        if text.count(before) != 1:
            raise ValueError(f"Expected exactly one private edit anchor: {before}")
        text = text.replace(before, after)
    target = OUTPUT / "stored_metadata.go"
    target.write_text(text + PRIVATE_READER)
    subprocess.run(["gofmt", "-w", str(target)], check=True)
    replacements[str(original)] = str(target)
    (OUTPUT / "overlay.json").write_text(json.dumps({"Replace": replacements}, indent=2) + "\n")
    files = []
    for source, private in replacements.items():
        before, after = Path(source).read_bytes(), Path(private).read_bytes()
        files.append(dict(source=str(Path(source).relative_to(BASE)),
                          baseline_sha256=hashlib.sha256(before).hexdigest(),
                          private_sha256=hashlib.sha256(after).hexdigest(),
                          diff="".join(difflib.unified_diff(before.decode().splitlines(True),
                                                           after.decode().splitlines(True),
                                                           fromfile=source, tofile=private))))
    receipt = dict(private_only=True, baseline_source_digest="c3faedefcc58f0a0f5ae0cef5f372ff08af4d67a7598bc02b76adf0d3bbd1659",
                   inherited_private_overlay=str(PARENT), output=str(OUTPUT), files=files,
                   native_scope="Only CharacterDisplay.LevelFraction in selected or world cache; ordinary C01f8 reload. World build floats and XP remain unchanged.",
                   fixture_path="/run/experiment/display-fraction.json",
                   guard="Fixed account/key/original Exo Titan, Level2/Light8/Power8/XP3210 and exact appearance; malformed/unsupported active fixture fails closed.")
    (OUTPUT / "source-receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(OUTPUT / "overlay.json")


if __name__ == "__main__":
    main()
