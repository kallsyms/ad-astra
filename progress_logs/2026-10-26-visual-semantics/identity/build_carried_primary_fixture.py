#!/usr/bin/env python3
"""Prepare an independent carried-item helper from the qualified starter recipe."""

import difflib
import hashlib
import json
import subprocess
from pathlib import Path


BASE = Path("/tmp/d1-visual-semantics-20261026/helmet-check-source")
PREVIOUS = Path("/tmp/d1-visual-semantics-20261026/identity-primary-overlay")
OUTPUT = Path("/tmp/d1-visual-semantics-20261026/identity-carried-overlay")


def main():
    OUTPUT.mkdir(exist_ok=False)
    text = (PREVIOUS / "main.go").read_text()
    text = text.replace('"github.com/kallsyms/ad-astra/v2/internal/db"',
                        '"github.com/kallsyms/ad-astra/v2/internal/db"\n\t"github.com/kallsyms/ad-astra/v2/internal/investment"')
    text = text.replace('if character.Level != 1 {',
                        'if character.Level != 1 || character.AccountID != "local-account" || (character.Class != "hunter" && character.Class != "warlock") {')
    marker = '\titems, err := scoped.ItemsForCharacter(ctx, character.ID)'
    assert text.count(marker) == 1
    text = text.replace(marker, '''
	account, err := scoped.CurrentAccount(ctx)
	if err != nil || account.SelectedCharacterID != character.ID {
		return fmt.Errorf("fixture requires this owned selected character")
	}
	history, err := investment.StoredCharacterHistory(character.ProgressionJSON)
	if err != nil || len(history) <= 615 || history[615] != investment.HistoryTrue {
		return fmt.Errorf("fixture requires independently qualified primary discovery")
	}
''' + marker)
    old_guard = '''	for _, item := range items {
		if item.CharacterID == character.ID && item.Bucket == "primary" {
			return fmt.Errorf("existing primary makes this grant ambiguous")
		}
	}'''
    new_guard = '''	equipped := 0
	for _, item := range items {
		if item.CharacterID != character.ID || item.Bucket != "primary" {
			continue
		}
		if item.Container != "equipped" || item.PublicHash != 481987224 || item.RawBAPKind != 0x8e0e {
			return fmt.Errorf("fixture expects only the original equipped Khvostov; no duplicate carried grant")
		}
		equipped++
	}
	if equipped != 1 {
		return fmt.Errorf("fixture requires exactly one original equipped primary")
	}'''
    assert old_guard in text
    text = text.replace(old_guard, new_guard)
    equip = '''	if err := scoped.APIMutate(ctx, db.APIMutation{
		Action: "EquipItem", CharacterID: character.ID, ItemKey: item.RuntimeKeyHex, ItemHash: 481987224,
	}); err != nil {
		return err
	}
'''
    assert equip in text
    text = text.replace(equip, "")
    text = text.replace("Disclosed unearned low-level Khvostov grant, not a mission reward",
                        "Disclosed unearned carried Khvostov for actual native Equip observation; not automatically equipped or a mission reward")
    (OUTPUT / "main.go").write_text(text)
    (OUTPUT / "import_talents.go").write_bytes((PREVIOUS / "import_talents.go").read_bytes())
    subprocess.run(["gofmt", "-w", str(OUTPUT / "main.go")], check=True)
    replacements = {str(BASE / "v2/cmd/d1-v2-server/main.go"): str(OUTPUT / "main.go"),
                    str(BASE / "v2/internal/db/import_talents.go"): str(OUTPUT / "import_talents.go")}
    (OUTPUT / "overlay.json").write_text(json.dumps({"Replace": replacements}, indent=2) + "\n")
    records = []
    for original, private in replacements.items():
        a, b = Path(original).read_text(), Path(private).read_text()
        records.append({"source": str(Path(original).relative_to(BASE)),
                        "base_sha256": hashlib.sha256(a.encode()).hexdigest(),
                        "private_sha256": hashlib.sha256(b.encode()).hexdigest(),
                        "diff": "".join(difflib.unified_diff(a.splitlines(True), b.splitlines(True), fromfile=original, tofile=private))})
    (OUTPUT / "source-receipt.json").write_text(json.dumps(records, indent=2) + "\n")
    print(OUTPUT / "overlay.json")


if __name__ == "__main__":
    main()
