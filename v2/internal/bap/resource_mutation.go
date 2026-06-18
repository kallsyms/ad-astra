package bap

import (
	"encoding/binary"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

const resourceMutationEnv = "D1_V2_RESOURCE_MUTATIONS"

type resourceMutation struct {
	fixture       string
	token         *uint32
	key           *uint64
	keys          []uint64
	values        []uint64
	op            string
	mode          string
	offset        int
	length        int
	lengthSet     bool
	value         uint64
	valueSet      bool
	keyBase       *uint64
	countRaw      *uint32
	sourceOffset  *int
	sourceFixture string
	sourceToken   *uint32
	sourceKey     *uint64
	sourceKeys    []uint64
}

func applyConfiguredResourceMutations(fixtureName string, list *ResourceList) error {
	spec := strings.TrimSpace(os.Getenv(resourceMutationEnv))
	if spec == "" {
		return nil
	}
	return applyResourceMutationSpec(fixtureName, spec, list)
}

func applyResourceMutationSpec(fixtureName string, spec string, list *ResourceList) error {
	mutations, err := parseResourceMutations(spec)
	if err != nil {
		return err
	}
	for _, mutation := range mutations {
		if mutation.fixture != "" && mutation.fixture != "*" && mutation.fixture != fixtureName {
			continue
		}
		if mutation.op == "list-from-fixture" {
			sourceList, err := resourceMutationSourceList(mutation)
			if err != nil {
				return err
			}
			applyResourceListFromFixture(list, sourceList)
			slog.Debug("v2 resource list mutation applied",
				"fixture", fixtureName,
				"op", mutation.op,
				"source_fixture", mutation.sourceFixture,
				"parents", len(list.Parents),
			)
			continue
		}
		if mutation.op == "merge-children-from-fixture" {
			sourceList, err := resourceMutationSourceList(mutation)
			if err != nil {
				return err
			}
			added, replaced, err := applyResourceMergeChildrenFromFixture(list, sourceList, mutation)
			if err != nil {
				return fmt.Errorf("fixture %s: %w", fixtureName, err)
			}
			slog.Debug("v2 resource list mutation applied",
				"fixture", fixtureName,
				"op", mutation.op,
				"source_fixture", mutation.sourceFixture,
				"added", added,
				"replaced", replaced,
			)
			continue
		}
		if mutation.op == "remove-children" {
			removed, err := applyResourceRemoveChildren(list, mutation)
			if err != nil {
				return fmt.Errorf("fixture %s: %w", fixtureName, err)
			}
			slog.Debug("v2 resource list mutation applied",
				"fixture", fixtureName,
				"op", mutation.op,
				"removed", removed,
			)
			continue
		}
		if mutation.op == "add-runtime-items-from-fixture" {
			added, replaced, err := applyResourceAddRuntimeItemsFromFixture(list, mutation)
			if err != nil {
				return fmt.Errorf("fixture %s: %w", fixtureName, err)
			}
			slog.Debug("v2 resource list mutation applied",
				"fixture", fixtureName,
				"op", mutation.op,
				"source_fixture", mutation.sourceFixture,
				"added", added,
				"replaced", replaced,
			)
			continue
		}
		var sourceBody []byte
		if mutation.op == "body-from-fixture" || mutation.op == "range-from-fixture" {
			body, err := resourceMutationSourceBody(mutation)
			if err != nil {
				return err
			}
			sourceBody = body
		}
		for pi := range list.Parents {
			parent := &list.Parents[pi]
			for ci := range parent.Children {
				child := &parent.Children[ci]
				if mutation.token != nil && child.Token != *mutation.token {
					continue
				}
				if mutation.key != nil && child.Key != *mutation.key {
					continue
				}
				if mutation.op == "body-from-fixture" {
					child.Body = append([]byte(nil), sourceBody...)
					slog.Debug("v2 resource mutation applied",
						"fixture", fixtureName,
						"token", fmt.Sprintf("0x%08x", child.Token),
						"key", fmt.Sprintf("0x%016x", child.Key),
						"op", mutation.op,
						"source_fixture", mutation.sourceFixture,
					)
					continue
				}
				if mutation.op == "range-from-fixture" {
					if err := applyResourceRangeFromFixture(child.Body, sourceBody, mutation); err != nil {
						return fmt.Errorf("fixture %s child token=0x%08x key=0x%016x: %w", fixtureName, child.Token, child.Key, err)
					}
					sourceOffset := mutation.offset
					if mutation.sourceOffset != nil {
						sourceOffset = *mutation.sourceOffset
					}
					slog.Debug("v2 resource mutation applied",
						"fixture", fixtureName,
						"token", fmt.Sprintf("0x%08x", child.Token),
						"key", fmt.Sprintf("0x%016x", child.Key),
						"op", mutation.op,
						"offset", mutation.offset,
						"len", mutation.length,
						"source_fixture", mutation.sourceFixture,
						"source_offset", sourceOffset,
					)
					continue
				}
				if mutation.op == "eb4b-progress-unlock-all" {
					body, err := applyEB4BProgressUnlockMutation(child.Body, mutation)
					if err != nil {
						return fmt.Errorf("fixture %s child token=0x%08x key=0x%016x: %w", fixtureName, child.Token, child.Key, err)
					}
					oldLen := len(child.Body)
					child.Body = body
					slog.Debug("v2 resource mutation applied",
						"fixture", fixtureName,
						"token", fmt.Sprintf("0x%08x", child.Token),
						"key", fmt.Sprintf("0x%016x", child.Key),
						"op", mutation.op,
						"mode", mutation.mode,
						"slots", eb4bProgressUnlockSlotLimit(mutation),
						"old_len", oldLen,
						"new_len", len(child.Body),
					)
					continue
				}
				if mutation.op == "eb4b-progress-triplet-max" {
					count, err := applyEB4BProgressTripletMaxMutation(child.Body, mutation)
					if err != nil {
						return fmt.Errorf("fixture %s child token=0x%08x key=0x%016x: %w", fixtureName, child.Token, child.Key, err)
					}
					slog.Debug("v2 resource mutation applied",
						"fixture", fixtureName,
						"token", fmt.Sprintf("0x%08x", child.Token),
						"key", fmt.Sprintf("0x%016x", child.Key),
						"op", mutation.op,
						"offset", mutation.offset,
						"len", mutation.length,
						"value", fmt.Sprintf("0x%08x", uint32(mutation.value)),
						"count", count,
					)
					continue
				}
				if mutation.op == "eb4b-progress-moon-clone-groups" {
					body, err := applyEB4BProgressMoonCloneGroupsMutation(child.Body)
					if err != nil {
						return fmt.Errorf("fixture %s child token=0x%08x key=0x%016x: %w", fixtureName, child.Token, child.Key, err)
					}
					oldLen := len(child.Body)
					child.Body = body
					slog.Debug("v2 resource mutation applied",
						"fixture", fixtureName,
						"token", fmt.Sprintf("0x%08x", child.Token),
						"key", fmt.Sprintf("0x%016x", child.Key),
						"op", mutation.op,
						"old_len", oldLen,
						"new_len", len(child.Body),
					)
					continue
				}
				if mutation.op == "eb4b-high-list-fill" {
					count, err := applyEB4BHighListFillMutation(child.Body, mutation)
					if err != nil {
						return fmt.Errorf("fixture %s child token=0x%08x key=0x%016x: %w", fixtureName, child.Token, child.Key, err)
					}
					sourceOffset := mutation.offset
					if mutation.sourceOffset != nil {
						sourceOffset = *mutation.sourceOffset
					}
					slog.Debug("v2 resource mutation applied",
						"fixture", fixtureName,
						"token", fmt.Sprintf("0x%08x", child.Token),
						"key", fmt.Sprintf("0x%016x", child.Key),
						"op", mutation.op,
						"offset", mutation.offset,
						"source_offset", sourceOffset,
						"slot_bits", mutation.length,
						"count", count,
					)
					continue
				}
				if mutation.op == "b5df-account-route-block" {
					body, err := applyB5DFAccountRouteBlockMutation(child.Body)
					if err != nil {
						return fmt.Errorf("fixture %s child token=0x%08x key=0x%016x: %w", fixtureName, child.Token, child.Key, err)
					}
					oldLen := len(child.Body)
					child.Body = body
					slog.Debug("v2 resource mutation applied",
						"fixture", fixtureName,
						"token", fmt.Sprintf("0x%08x", child.Token),
						"key", fmt.Sprintf("0x%016x", child.Key),
						"op", mutation.op,
						"old_len", oldLen,
						"new_len", len(child.Body),
					)
					continue
				}
				if mutation.op == "b5df-account-route-counter" {
					if !mutation.valueSet {
						return fmt.Errorf("fixture %s child token=0x%08x key=0x%016x: b5df-account-route-counter requires value", fixtureName, child.Token, child.Key)
					}
					if mutation.value > 0xffffffff {
						return fmt.Errorf("fixture %s child token=0x%08x key=0x%016x: b5df-account-route-counter value 0x%x exceeds uint32", fixtureName, child.Token, child.Key, mutation.value)
					}
					body, err := applyB5DFAccountRouteCounterMutation(child.Body, uint32(mutation.value))
					if err != nil {
						return fmt.Errorf("fixture %s child token=0x%08x key=0x%016x: %w", fixtureName, child.Token, child.Key, err)
					}
					oldLen := len(child.Body)
					child.Body = body
					slog.Debug("v2 resource mutation applied",
						"fixture", fixtureName,
						"token", fmt.Sprintf("0x%08x", child.Token),
						"key", fmt.Sprintf("0x%016x", child.Key),
						"op", mutation.op,
						"value", fmt.Sprintf("0x%08x", uint32(mutation.value)),
						"old_len", oldLen,
						"new_len", len(child.Body),
					)
					continue
				}
				if mutation.op == "b5df-selected-route-block" {
					body, err := applyB5DFSelectedRouteBlockMutation(child.Body)
					if err != nil {
						return fmt.Errorf("fixture %s child token=0x%08x key=0x%016x: %w", fixtureName, child.Token, child.Key, err)
					}
					oldLen := len(child.Body)
					child.Body = body
					slog.Debug("v2 resource mutation applied",
						"fixture", fixtureName,
						"token", fmt.Sprintf("0x%08x", child.Token),
						"key", fmt.Sprintf("0x%016x", child.Key),
						"op", mutation.op,
						"old_len", oldLen,
						"new_len", len(child.Body),
					)
					continue
				}
				if mutation.op == "b5df-selected-route-counter" {
					if !mutation.valueSet {
						return fmt.Errorf("fixture %s child token=0x%08x key=0x%016x: b5df-selected-route-counter requires value", fixtureName, child.Token, child.Key)
					}
					if mutation.value > 0xffffffff {
						return fmt.Errorf("fixture %s child token=0x%08x key=0x%016x: b5df-selected-route-counter value 0x%x exceeds uint32", fixtureName, child.Token, child.Key, mutation.value)
					}
					body, err := applyB5DFSelectedRouteCounterMutation(child.Body, uint32(mutation.value))
					if err != nil {
						return fmt.Errorf("fixture %s child token=0x%08x key=0x%016x: %w", fixtureName, child.Token, child.Key, err)
					}
					oldLen := len(child.Body)
					child.Body = body
					slog.Debug("v2 resource mutation applied",
						"fixture", fixtureName,
						"token", fmt.Sprintf("0x%08x", child.Token),
						"key", fmt.Sprintf("0x%016x", child.Key),
						"op", mutation.op,
						"value", fmt.Sprintf("0x%08x", uint32(mutation.value)),
						"old_len", oldLen,
						"new_len", len(child.Body),
					)
					continue
				}
				if err := applyResourceMutation(child.Body, mutation); err != nil {
					return fmt.Errorf("fixture %s child token=0x%08x key=0x%016x: %w", fixtureName, child.Token, child.Key, err)
				}
				slog.Debug("v2 resource mutation applied",
					"fixture", fixtureName,
					"token", fmt.Sprintf("0x%08x", child.Token),
					"key", fmt.Sprintf("0x%016x", child.Key),
					"op", mutation.op,
					"offset", mutation.offset,
					"len", mutation.length,
					"value", fmt.Sprintf("0x%x", mutation.value),
				)
			}
		}
	}
	return nil
}

func parseResourceMutations(spec string) ([]resourceMutation, error) {
	parts := strings.Split(spec, ";")
	out := make([]resourceMutation, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		mutation, err := parseResourceMutation(part)
		if err != nil {
			return nil, err
		}
		out = append(out, mutation)
	}
	return out, nil
}

func parseResourceMutation(spec string) (resourceMutation, error) {
	mutation := resourceMutation{fixture: "*", length: 1}
	for _, field := range strings.Split(spec, ",") {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		key, value, ok := strings.Cut(field, "=")
		if !ok {
			return resourceMutation{}, fmt.Errorf("resource mutation field %q missing '='", field)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		switch key {
		case "fixture":
			mutation.fixture = value
		case "token":
			parsed, err := parseMutationUint32(value)
			if err != nil {
				return resourceMutation{}, fmt.Errorf("token: %w", err)
			}
			mutation.token = &parsed
		case "key":
			if value == "*" {
				mutation.key = nil
				continue
			}
			parsed, err := parseMutationUint64(value)
			if err != nil {
				return resourceMutation{}, fmt.Errorf("key: %w", err)
			}
			mutation.key = &parsed
		case "keys":
			parsed, err := parseMutationUint64List(value)
			if err != nil {
				return resourceMutation{}, fmt.Errorf("keys: %w", err)
			}
			mutation.keys = parsed
		case "values", "kinds", "raw_kinds", "raw-kinds":
			parsed, err := parseMutationUint64List(value)
			if err != nil {
				return resourceMutation{}, fmt.Errorf("%s: %w", key, err)
			}
			mutation.values = parsed
		case "op":
			mutation.op = value
		case "mode":
			mutation.mode = value
		case "offset", "bit":
			parsed, err := parseMutationInt(value)
			if err != nil {
				return resourceMutation{}, fmt.Errorf("%s: %w", key, err)
			}
			mutation.offset = parsed
		case "len", "width", "slots":
			parsed, err := parseMutationInt(value)
			if err != nil {
				return resourceMutation{}, fmt.Errorf("%s: %w", key, err)
			}
			mutation.length = parsed
			mutation.lengthSet = true
		case "value":
			parsed, err := parseMutationUint64(value)
			if err != nil {
				return resourceMutation{}, fmt.Errorf("value: %w", err)
			}
			mutation.value = parsed
			mutation.valueSet = true
		case "key_base", "key-base":
			parsed, err := parseMutationUint64(value)
			if err != nil {
				return resourceMutation{}, fmt.Errorf("%s: %w", key, err)
			}
			mutation.keyBase = &parsed
		case "count", "count_raw", "count-raw":
			parsed, err := parseMutationUint32(value)
			if err != nil {
				return resourceMutation{}, fmt.Errorf("%s: %w", key, err)
			}
			mutation.countRaw = &parsed
		case "source_fixture", "source-fixture":
			mutation.sourceFixture = value
		case "source_offset", "source-offset":
			parsed, err := parseMutationInt(value)
			if err != nil {
				return resourceMutation{}, fmt.Errorf("%s: %w", key, err)
			}
			mutation.sourceOffset = &parsed
		case "source_token", "source-token":
			parsed, err := parseMutationUint32(value)
			if err != nil {
				return resourceMutation{}, fmt.Errorf("%s: %w", key, err)
			}
			mutation.sourceToken = &parsed
		case "source_key", "source-key":
			if value == "*" {
				mutation.sourceKey = nil
				continue
			}
			parsed, err := parseMutationUint64(value)
			if err != nil {
				return resourceMutation{}, fmt.Errorf("%s: %w", key, err)
			}
			mutation.sourceKey = &parsed
		case "source_keys", "source-keys":
			parsed, err := parseMutationUint64List(value)
			if err != nil {
				return resourceMutation{}, fmt.Errorf("%s: %w", key, err)
			}
			mutation.sourceKeys = parsed
		default:
			return resourceMutation{}, fmt.Errorf("unknown resource mutation field %q", key)
		}
	}
	if mutation.op == "" {
		return resourceMutation{}, fmt.Errorf("resource mutation %q missing op", spec)
	}
	if mutation.length <= 0 {
		return resourceMutation{}, fmt.Errorf("resource mutation length must be positive")
	}
	return mutation, nil
}

func resourceMutationSourceBody(mutation resourceMutation) ([]byte, error) {
	if strings.TrimSpace(mutation.sourceFixture) == "" {
		return nil, fmt.Errorf("body-from-fixture mutation missing source_fixture")
	}
	fixture, ok, err := LoadNamedResourceFixture(mutation.sourceFixture)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("body-from-fixture source fixture %q unavailable", mutation.sourceFixture)
	}
	sourceToken := mutation.sourceToken
	if sourceToken == nil {
		sourceToken = mutation.token
	}
	sourceKey := mutation.sourceKey
	if sourceKey == nil {
		sourceKey = mutation.key
	}
	for _, parent := range fixture.List.Parents {
		for _, child := range parent.Children {
			if sourceToken != nil && child.Token != *sourceToken {
				continue
			}
			if sourceKey != nil && child.Key != *sourceKey {
				continue
			}
			return append([]byte(nil), child.Body...), nil
		}
	}
	return nil, fmt.Errorf("body-from-fixture source child not found in %q", mutation.sourceFixture)
}

func resourceMutationSourceList(mutation resourceMutation) (ResourceList, error) {
	if strings.TrimSpace(mutation.sourceFixture) == "" {
		return ResourceList{}, fmt.Errorf("list-from-fixture mutation missing source_fixture")
	}
	fixture, ok, err := LoadNamedResourceFixture(mutation.sourceFixture)
	if err != nil {
		return ResourceList{}, err
	}
	if !ok {
		return ResourceList{}, fmt.Errorf("list-from-fixture source fixture %q unavailable", mutation.sourceFixture)
	}
	return fixture.List.Clone(), nil
}

type resourceParentIdentity struct {
	parentType uint32
	key        uint64
	flags      uint32
}

func applyResourceListFromFixture(list *ResourceList, source ResourceList) {
	sequences := make(map[resourceParentIdentity][]uint32)
	for _, parent := range list.Parents {
		identity := resourceParentIdentity{
			parentType: parent.Type,
			key:        parent.Key,
			flags:      uint32(parent.Flags),
		}
		sequences[identity] = append(sequences[identity], parent.Sequence)
	}
	used := make(map[resourceParentIdentity]int)
	for i := range source.Parents {
		parent := &source.Parents[i]
		identity := resourceParentIdentity{
			parentType: parent.Type,
			key:        parent.Key,
			flags:      uint32(parent.Flags),
		}
		index := used[identity]
		if candidates := sequences[identity]; index < len(candidates) {
			parent.Sequence = candidates[index]
			used[identity] = index + 1
			continue
		}
		if i < len(list.Parents) {
			parent.Sequence = list.Parents[i].Sequence
		}
	}
	*list = source
}

func applyResourceMergeChildrenFromFixture(list *ResourceList, source ResourceList, mutation resourceMutation) (int, int, error) {
	added := 0
	replaced := 0
	matchedSource := 0
	for _, sourceParent := range source.Parents {
		targetParent := findResourceParentForMerge(list, sourceParent)
		if targetParent == nil {
			parent := ResourceParent{
				Type:     sourceParent.Type,
				Key:      sourceParent.Key,
				Sequence: sourceParent.Sequence,
				Flags:    sourceParent.Flags,
				Children: make([]ResourceChild, 0),
			}
			list.Parents = append(list.Parents, parent)
			targetParent = &list.Parents[len(list.Parents)-1]
		}
		for _, sourceChild := range sourceParent.Children {
			if !resourceChildMatchesSourceMutation(sourceChild, mutation) {
				continue
			}
			matchedSource++
			child := ResourceChild{
				Token: sourceChild.Token,
				Key:   sourceChild.Key,
				Body:  append([]byte(nil), sourceChild.Body...),
			}
			if index := findResourceChildIndex(targetParent.Children, child.Token, child.Key); index >= 0 {
				targetParent.Children[index] = child
				replaced++
				continue
			}
			targetParent.Children = append(targetParent.Children, child)
			added++
		}
	}
	if matchedSource == 0 {
		return 0, 0, fmt.Errorf("merge-children-from-fixture matched no source children")
	}
	return added, replaced, nil
}

func applyResourceAddRuntimeItemsFromFixture(list *ResourceList, mutation resourceMutation) (int, int, error) {
	if mutation.keyBase == nil {
		return 0, 0, fmt.Errorf("add-runtime-items-from-fixture requires key_base")
	}
	if len(mutation.values) == 0 {
		return 0, 0, fmt.Errorf("add-runtime-items-from-fixture requires values")
	}
	sourceMutation := mutation
	if sourceMutation.sourceToken == nil && sourceMutation.token == nil {
		token := BAP7BTokenRuntimeItem
		sourceMutation.sourceToken = &token
	}
	sourceBody, err := resourceMutationSourceBody(sourceMutation)
	if err != nil {
		return 0, 0, err
	}
	if len(sourceBody)*8 < itemKindBitOffset+itemKindBitWidth {
		return 0, 0, fmt.Errorf("source runtime item body too short for kind rewrite: len=%d", len(sourceBody))
	}
	parent := findResourceParentForRuntimeItemAdd(list)
	if parent == nil {
		return 0, 0, fmt.Errorf("no resource parent available for runtime item add")
	}
	added := 0
	replaced := 0
	for _, rawKind := range mutation.values {
		if rawKind > 0xffff {
			return added, replaced, fmt.Errorf("runtime item raw kind 0x%x exceeds uint16", rawKind)
		}
		if *mutation.keyBase > ^uint64(0)-rawKind {
			return added, replaced, fmt.Errorf("runtime item key base 0x%x plus kind 0x%x overflows uint64", *mutation.keyBase, rawKind)
		}
		runtimeKey := *mutation.keyBase + rawKind
		body := append([]byte(nil), sourceBody...)
		rewriteRuntimeItemRow(body, runtimeKey, uint16(rawKind))
		child := ResourceChild{
			Token: BAP7BTokenRuntimeItem,
			Key:   runtimeKey,
			Body:  body,
		}
		if index := findResourceChildIndex(parent.Children, child.Token, child.Key); index >= 0 {
			parent.Children[index] = child
			replaced++
			continue
		}
		parent.Children = append(parent.Children, child)
		added++
	}
	return added, replaced, nil
}

func applyEB4BHighListFillMutation(body []byte, mutation resourceMutation) (int, error) {
	if mutation.keyBase == nil {
		return 0, fmt.Errorf("eb4b-high-list-fill requires key_base")
	}
	if len(mutation.values) == 0 {
		return 0, fmt.Errorf("eb4b-high-list-fill requires values")
	}
	if mutation.length <= itemReferenceKindBeforeKey+64 {
		return 0, fmt.Errorf("eb4b-high-list-fill slot width %d too small", mutation.length)
	}
	sourceOffset := mutation.offset
	if mutation.sourceOffset != nil {
		sourceOffset = *mutation.sourceOffset
	}
	bitLen := len(body) * 8
	if sourceOffset < 0 || sourceOffset+mutation.length > bitLen {
		return 0, fmt.Errorf("eb4b-high-list-fill source range bit=%d width=%d exceeds body bit length %d", sourceOffset, mutation.length, bitLen)
	}
	if mutation.offset < 0 || mutation.offset+(len(mutation.values)-1)*mutation.length+mutation.length > bitLen {
		return 0, fmt.Errorf("eb4b-high-list-fill target range bit=%d slots=%d width=%d exceeds body bit length %d", mutation.offset, len(mutation.values), mutation.length, bitLen)
	}
	for index, rawKind := range mutation.values {
		if rawKind > 0xffff {
			return index, fmt.Errorf("eb4b-high-list-fill raw kind 0x%x exceeds uint16", rawKind)
		}
		if *mutation.keyBase > ^uint64(0)-rawKind {
			return index, fmt.Errorf("eb4b-high-list-fill key base 0x%x plus kind 0x%x overflows uint64", *mutation.keyBase, rawKind)
		}
		targetOffset := mutation.offset + index*mutation.length
		copyMSBBitRangeWithin(body, sourceOffset, targetOffset, mutation.length)
		writeMSBUintBits(body, targetOffset, itemKindBitWidth, rawKind)
		writeMSBUintBits(body, targetOffset+itemReferenceKindBeforeKey, 64, *mutation.keyBase+rawKind)
	}
	return len(mutation.values), nil
}

func copyMSBBitRangeWithin(buf []byte, sourceOffset int, targetOffset int, width int) {
	bits := make([]bool, width)
	for i := 0; i < width; i++ {
		bits[i] = readMSBUintBits(buf, sourceOffset+i, 1) != 0
	}
	for i, bit := range bits {
		setMSBBit(buf, targetOffset+i, bit)
	}
}

func findResourceParentForRuntimeItemAdd(list *ResourceList) *ResourceParent {
	if len(list.Parents) == 0 {
		return nil
	}
	if len(list.Parents) == 1 {
		return &list.Parents[0]
	}
	for i := range list.Parents {
		parent := &list.Parents[i]
		for _, child := range parent.Children {
			if child.Token == BAP7BTokenRuntimeItem {
				return parent
			}
		}
	}
	return &list.Parents[0]
}

func findResourceParentForMerge(list *ResourceList, source ResourceParent) *ResourceParent {
	for i := range list.Parents {
		parent := &list.Parents[i]
		if parent.Type == source.Type && parent.Key == source.Key && parent.Flags == source.Flags {
			return parent
		}
	}
	if len(list.Parents) == 1 {
		return &list.Parents[0]
	}
	return nil
}

func applyResourceRemoveChildren(list *ResourceList, mutation resourceMutation) (int, error) {
	if mutation.token == nil && mutation.key == nil && len(mutation.keys) == 0 {
		return 0, fmt.Errorf("remove-children requires token, key, or keys")
	}
	removed := 0
	for pi := range list.Parents {
		parent := &list.Parents[pi]
		kept := parent.Children[:0]
		for _, child := range parent.Children {
			if resourceChildMatchesMutation(child, mutation) {
				removed++
				continue
			}
			kept = append(kept, child)
		}
		parent.Children = kept
	}
	return removed, nil
}

func findResourceChildIndex(children []ResourceChild, token uint32, key uint64) int {
	for i, child := range children {
		if child.Token == token && child.Key == key {
			return i
		}
	}
	return -1
}

func resourceChildMatchesSourceMutation(child ResourceChild, mutation resourceMutation) bool {
	token := mutation.sourceToken
	if token == nil {
		token = mutation.token
	}
	if token != nil && child.Token != *token {
		return false
	}
	if len(mutation.sourceKeys) > 0 {
		return uint64ListContains(mutation.sourceKeys, child.Key)
	}
	key := mutation.sourceKey
	if key == nil {
		key = mutation.key
	}
	if key != nil && child.Key != *key {
		return false
	}
	return true
}

func resourceChildMatchesMutation(child ResourceChild, mutation resourceMutation) bool {
	if mutation.token != nil && child.Token != *mutation.token {
		return false
	}
	if len(mutation.keys) > 0 && !uint64ListContains(mutation.keys, child.Key) {
		return false
	}
	if mutation.key != nil && child.Key != *mutation.key {
		return false
	}
	return true
}

func uint64ListContains(values []uint64, value uint64) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

func applyResourceRangeFromFixture(body []byte, sourceBody []byte, mutation resourceMutation) error {
	sourceOffset := mutation.offset
	if mutation.sourceOffset != nil {
		sourceOffset = *mutation.sourceOffset
	}
	if mutation.offset < 0 || mutation.offset+mutation.length > len(body) {
		return fmt.Errorf("range-from-fixture destination range offset=%d len=%d exceeds body length %d", mutation.offset, mutation.length, len(body))
	}
	if sourceOffset < 0 || sourceOffset+mutation.length > len(sourceBody) {
		return fmt.Errorf("range-from-fixture source range offset=%d len=%d exceeds source body length %d", sourceOffset, mutation.length, len(sourceBody))
	}
	copy(body[mutation.offset:mutation.offset+mutation.length], sourceBody[sourceOffset:sourceOffset+mutation.length])
	return nil
}

func applyResourceMutation(body []byte, mutation resourceMutation) error {
	switch mutation.op {
	case "byte-or", "byte-xor", "byte-set":
		if mutation.value > 0xff {
			return fmt.Errorf("%s value 0x%x exceeds one byte", mutation.op, mutation.value)
		}
		if mutation.offset < 0 || mutation.offset+mutation.length > len(body) {
			return fmt.Errorf("%s range offset=%d len=%d exceeds body length %d", mutation.op, mutation.offset, mutation.length, len(body))
		}
		value := byte(mutation.value)
		for i := 0; i < mutation.length; i++ {
			switch mutation.op {
			case "byte-or":
				body[mutation.offset+i] |= value
			case "byte-xor":
				body[mutation.offset+i] ^= value
			case "byte-set":
				body[mutation.offset+i] = value
			}
		}
		return nil
	case "u32-or", "u32-xor", "u32-set":
		if mutation.value > 0xffffffff {
			return fmt.Errorf("%s value 0x%x exceeds uint32", mutation.op, mutation.value)
		}
		if mutation.offset < 0 || mutation.offset+mutation.length > len(body) {
			return fmt.Errorf("%s range offset=%d len=%d exceeds body length %d", mutation.op, mutation.offset, mutation.length, len(body))
		}
		if mutation.length%4 != 0 {
			return fmt.Errorf("%s length %d is not a multiple of 4", mutation.op, mutation.length)
		}
		value := uint32(mutation.value)
		for offset := mutation.offset; offset < mutation.offset+mutation.length; offset += 4 {
			word := binary.BigEndian.Uint32(body[offset : offset+4])
			switch mutation.op {
			case "u32-or":
				word |= value
			case "u32-xor":
				word ^= value
			case "u32-set":
				word = value
			}
			binary.BigEndian.PutUint32(body[offset:offset+4], word)
		}
		return nil
	case "bit-set", "bit-clear", "bit-xor":
		bitLen := len(body) * 8
		if mutation.offset < 0 || mutation.offset+mutation.length > bitLen {
			return fmt.Errorf("%s range bit=%d width=%d exceeds body bit length %d", mutation.op, mutation.offset, mutation.length, bitLen)
		}
		for i := 0; i < mutation.length; i++ {
			bit := mutation.offset + i
			switch mutation.op {
			case "bit-set":
				setMSBBit(body, bit, true)
			case "bit-clear":
				setMSBBit(body, bit, false)
			case "bit-xor":
				setMSBBit(body, bit, readMSBUintBits(body, bit, 1) == 0)
			}
		}
		return nil
	case "bit-write":
		if mutation.length > 64 {
			return fmt.Errorf("bit-write width %d exceeds 64", mutation.length)
		}
		if mutation.offset < 0 || mutation.offset+mutation.length > len(body)*8 {
			return fmt.Errorf("bit-write range bit=%d width=%d exceeds body bit length %d", mutation.offset, mutation.length, len(body)*8)
		}
		writeMSBUintBits(body, mutation.offset, mutation.length, mutation.value)
		return nil
	default:
		return fmt.Errorf("unknown resource mutation op %q", mutation.op)
	}
}

func parseMutationInt(text string) (int, error) {
	value, err := strconv.ParseInt(strings.TrimSpace(text), 0, 64)
	if err != nil {
		return 0, err
	}
	if int64(int(value)) != value {
		return 0, fmt.Errorf("value %d overflows int", value)
	}
	return int(value), nil
}

func parseMutationUint32(text string) (uint32, error) {
	value, err := strconv.ParseUint(strings.TrimSpace(text), 0, 32)
	return uint32(value), err
}

func parseMutationUint64(text string) (uint64, error) {
	return strconv.ParseUint(strings.TrimSpace(text), 0, 64)
}

func parseMutationUint64List(text string) ([]uint64, error) {
	fields := strings.FieldsFunc(text, func(r rune) bool {
		return r == '+' || r == '|' || r == '/'
	})
	out := make([]uint64, 0, len(fields))
	for _, field := range fields {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		value, err := parseMutationUint64(field)
		if err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("empty uint64 list")
	}
	return out, nil
}
