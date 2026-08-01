package bap

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

const debugMoonWorldsGraveItemPatchesEnv = "D1_DEBUG_MOON_WORLDS_GRAVE_ITEM_PATCHES"

// applyDebugRuntimeItemPatches applies narrow byte-range overlays to captured
// runtime item rows. It exists for live reverse-engineering probes and is only
// called for the Moon World's Grave inventory fixture.
//
// The format is:
//
//	<runtime-key>@<byte-offset>=<hex-bytes>[;<runtime-key>@<byte-offset>=<hex-bytes>...]
//
// Runtime keys and offsets accept Go integer syntax, so both decimal and 0x
// forms work. A bare 16-character runtime key is interpreted as hexadecimal.
func applyDebugRuntimeItemPatches(list *ResourceList, spec string) error {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return nil
	}
	if list == nil {
		return fmt.Errorf("%s: nil resource list", debugMoonWorldsGraveItemPatchesEnv)
	}

	for patchIndex, rawPatch := range strings.Split(spec, ";") {
		rawPatch = strings.TrimSpace(rawPatch)
		if rawPatch == "" {
			continue
		}
		selector, valueHex, ok := strings.Cut(rawPatch, "=")
		if !ok {
			return fmt.Errorf("%s patch %d: missing '='", debugMoonWorldsGraveItemPatchesEnv, patchIndex)
		}
		keyText, offsetText, ok := strings.Cut(strings.TrimSpace(selector), "@")
		if !ok {
			return fmt.Errorf("%s patch %d: missing '@'", debugMoonWorldsGraveItemPatchesEnv, patchIndex)
		}
		key, err := parseDebugRuntimeItemPatchUint64(keyText, true)
		if err != nil {
			return fmt.Errorf("%s patch %d runtime key: %w", debugMoonWorldsGraveItemPatchesEnv, patchIndex, err)
		}
		offset, err := parseDebugRuntimeItemPatchUint64(offsetText, false)
		if err != nil {
			return fmt.Errorf("%s patch %d byte offset: %w", debugMoonWorldsGraveItemPatchesEnv, patchIndex, err)
		}
		replacement, err := hex.DecodeString(strings.TrimSpace(valueHex))
		if err != nil {
			return fmt.Errorf("%s patch %d replacement: %w", debugMoonWorldsGraveItemPatchesEnv, patchIndex, err)
		}
		if len(replacement) == 0 {
			return fmt.Errorf("%s patch %d: empty replacement", debugMoonWorldsGraveItemPatchesEnv, patchIndex)
		}

		found := false
		for parentIndex := range list.Parents {
			for childIndex := range list.Parents[parentIndex].Children {
				child := &list.Parents[parentIndex].Children[childIndex]
				if child.Token != runtimeItemChildToken || child.Key != key {
					continue
				}
				if offset > uint64(len(child.Body)) || uint64(len(replacement)) > uint64(len(child.Body))-offset {
					return fmt.Errorf(
						"%s patch %d: range %#x..%#x exceeds runtime row length %#x",
						debugMoonWorldsGraveItemPatchesEnv,
						patchIndex,
						offset,
						offset+uint64(len(replacement)),
						len(child.Body),
					)
				}
				copy(child.Body[int(offset):int(offset)+len(replacement)], replacement)
				found = true
			}
		}
		if !found {
			return fmt.Errorf("%s patch %d: runtime item key %#016x not found", debugMoonWorldsGraveItemPatchesEnv, patchIndex, key)
		}
	}
	return nil
}

func parseDebugRuntimeItemPatchUint64(text string, bareHex bool) (uint64, error) {
	text = strings.TrimSpace(text)
	base := 0
	if bareHex && !strings.HasPrefix(text, "0x") && !strings.HasPrefix(text, "0X") {
		base = 16
	}
	value, err := strconv.ParseUint(text, base, 64)
	if err != nil {
		return 0, err
	}
	return value, nil
}
