#!/usr/bin/env python3
"""Prepare the bounded private P3 refresh probe; never edit serving source."""

import difflib
import hashlib
import json
import subprocess
from pathlib import Path


BASE = Path("/tmp/d1-visual-semantics-20261026/helmet-check-source")
OUTPUT = Path("/tmp/d1-visual-semantics-20261026/identity-roster-overlay")

HELPER = r'''
// privateIdentityRosterRefresh is an isolated native-consumer probe. It never
// mutates the database, and is absent from the ordinary server binary/source.
func (s *Session) privateIdentityRosterRefresh(ctx context.Context) error {
    if s.role != "main" || s.server == nil || s.server.Store == nil {
        return nil
    }
    data, err := os.ReadFile("/run/experiment/roster-refresh.json")
    if os.IsNotExist(err) {
        return nil
    }
    if err != nil {
        return err
    }
    var request struct {
        Nonce string `json:"nonce"`
        AccountID string `json:"account_id"`
        CharacterKey string `json:"character_key"`
        AppearanceHex string `json:"appearance_hex"`
    }
    if err := json.Unmarshal(data, &request); err != nil {
        return err
    }
    if request.Nonce == "" || request.Nonce == s.privateIdentityRosterNonce {
        return nil
    }
    if request.AccountID != "local-account" || request.CharacterKey != "200000000ef35ec8" {
        return fmt.Errorf("private roster request ownership guard")
    }
    account, characters, err := s.rosterDatabaseState(ctx)
    if err != nil {
        return err
    }
    if account.ID != request.AccountID || account.SelectedCharacterID != "titan-light8" {
        return fmt.Errorf("private roster selected ownership guard")
    }
    matched := false
    for _, character := range characters {
        if character.ID != "titan-light8" {
            continue
        }
        if character.RuntimeKeyHex != request.CharacterKey || character.AccountID != account.ID ||
            character.Class != "titan" || character.Race != "human" || character.Gender != "masculine" {
            return fmt.Errorf("private roster character identity guard")
        }
        appearance, err := db.CharacterAppearance(character.AppearanceJSON)
        if err != nil || len(appearance) != 30 || fmt.Sprintf("%x", appearance) != request.AppearanceHex ||
            appearance[29] >> 6 != 1 || appearance[29] & 63 != 0 {
            return fmt.Errorf("private roster exact appearance/helmet guard")
        }
        matched = true
    }
    if !matched {
        return fmt.Errorf("private roster target missing")
    }
    items, err := s.server.Store.ListItems(ctx)
    if err != nil {
        return err
    }
    generated, err := BuildCharacterRoster(account, characters, 0, items...)
    if err != nil {
        return err
    }
    resource, err := ParseCharacterRoster(generated)
    if err != nil {
        return err
    }
    accountKey, err := parseHexUint64(account.ParentKeyHex)
    if err != nil || len(resource.Parents) != 1 || resource.Parents[0].Key != accountKey ||
        resource.Parents[0].Type != ResourceParentRoster {
        return fmt.Errorf("private roster parent guard")
    }
    sequence := s.nextResourceSeqForParent(ctx, ResourceParentRoster, accountKey, 1)
    resource.Parents[0].Sequence = sequence
    payload, err := resource.MarshalPayload()
    if err != nil {
        return err
    }
    if err := s.sendEncrypted(ctx, MsgResourceList, s.nextAppSeq(ctx), payload); err != nil {
        return err
    }
    s.privateIdentityRosterNonce = request.Nonce
    slog.Info("private identity roster refresh", "nonce", request.Nonce, "sequence", sequence)
    return nil
}
'''


def main():
    OUTPUT.mkdir(parents=True, exist_ok=True)
    replacements = {}
    receipts = []
    for relative in ("v2/internal/bap/server.go", "v2/internal/bap/roster.go"):
        original = (BASE / relative).read_text()
        if relative.endswith("server.go"):
            changed = original.replace("type Session struct {\n", "type Session struct {\n\tprivateIdentityRosterNonce string // Private single-owner probe, main read loop only.\n", 1)
            before = "\tcase MsgKeepaliveReq:\n\t\treturn s.sendEncryptedStatus(ctx, MsgKeepaliveStatus, plain.Context, StatusOK)"
            after = "\tcase MsgKeepaliveReq:\n\t\tif err := s.privateIdentityRosterRefresh(ctx); err != nil {\n\t\t\tslog.Warn(\"private identity roster refresh rejected\", \"err\", err)\n\t\t}\n\t\treturn s.sendEncryptedStatus(ctx, MsgKeepaliveStatus, plain.Context, StatusOK)"
            assert changed.count(before) == 1
            changed = changed.replace(before, after, 1)
        else:
            changed = original.replace('"context"', '"context"\n\t"encoding/json"\n\t"log/slog"\n\t"os"', 1) + HELPER
        destination = OUTPUT / Path(relative).name
        destination.write_text(changed)
        subprocess.run(["gofmt", "-w", str(destination)], check=True)
        changed = destination.read_text()
        replacements[str(BASE / relative)] = str(destination)
        receipts.append({"source": relative, "base_sha256": hashlib.sha256(original.encode()).hexdigest(),
                         "private_sha256": hashlib.sha256(changed.encode()).hexdigest(),
                         "diff": "".join(difflib.unified_diff(original.splitlines(True), changed.splitlines(True), fromfile=relative, tofile="PRIVATE/" + relative))})
    (OUTPUT / "overlay.json").write_text(json.dumps({"Replace": replacements}, indent=2) + "\n")
    (OUTPUT / "source-receipt.json").write_text(json.dumps(receipts, indent=2) + "\n")
    print(OUTPUT / "overlay.json")


if __name__ == "__main__":
    main()
