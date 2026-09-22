package bap

import (
	"fmt"
	"strings"
)

const QuestProgressionInitial975BTo98B4 = "initial_975b_to_98b4"
const QuestProgressionZavalaRestoration = "zavala_restoration"

// The June 16 Titan's normal Zavala turn-in: request 1612, p0 1613,
// p4 1614, completion 1618. These remain capture-backed quest deltas;
// durable login reprojection and general quest evaluation are separate work.
func buildZavalaQuestBundle(parentType, sequence uint32) ([]byte, ResourceList, error) {
	name := "zavala-restoration-p4"
	if parentType == 0 {
		name = "zavala-restoration-p0"
	}
	fixture, ok, err := LoadNamedResourceFixture(name)
	if err != nil {
		return nil, ResourceList{}, err
	}
	if !ok {
		return nil, ResourceList{}, fmt.Errorf("missing quest fixture %q", name)
	}
	list, err := ParseResourceListPayload(fixture.Payload)
	if err != nil {
		return nil, ResourceList{}, err
	}
	if len(list.Parents) != 1 || list.Parents[0].Type != parentType {
		return nil, ResourceList{}, fmt.Errorf("unexpected quest fixture parent")
	}
	if sequence != 0 {
		list.Parents[0].Sequence = sequence
	}
	payload, err := list.MarshalPayload()
	return payload, list, err
}

func BuildQuestProgressionCharacterStateBundle(marker string, sequence uint32) ([]byte, ResourceList, error) {
	if marker == QuestProgressionZavalaRestoration {
		return buildZavalaQuestBundle(0, sequence)
	}
	if normalizeQuestProgressionMarker(marker) != QuestProgressionInitial975BTo98B4 {
		return nil, ResourceList{}, fmt.Errorf("unsupported quest progression marker %q", marker)
	}
	list := initialQuestCharacter()
	if len(list.Parents) != 1 {
		return nil, ResourceList{}, fmt.Errorf("quest progression p0 fixture parent count = %d, want 1", len(list.Parents))
	}
	if sequence != 0 {
		list.Parents[0].Sequence = sequence
	}
	rewritten, err := list.MarshalPayload()
	if err != nil {
		return nil, ResourceList{}, err
	}
	return rewritten, list, nil
}

func BuildQuestProgressionBundle(marker string, sequence uint32) ([]byte, ResourceList, error) {
	if marker == QuestProgressionZavalaRestoration {
		return buildZavalaQuestBundle(4, sequence)
	}
	if normalizeQuestProgressionMarker(marker) != QuestProgressionInitial975BTo98B4 {
		return nil, ResourceList{}, fmt.Errorf("unsupported quest progression marker %q", marker)
	}
	list := initialQuestProgression()
	if len(list.Parents) != 1 {
		return nil, ResourceList{}, fmt.Errorf("quest progression fixture parent count = %d, want 1", len(list.Parents))
	}
	if sequence != 0 {
		list.Parents[0].Sequence = sequence
	}
	rewritten, err := list.MarshalPayload()
	if err != nil {
		return nil, ResourceList{}, err
	}
	return rewritten, list, nil
}

func normalizeQuestProgressionMarker(marker string) string {
	text := strings.ToLower(strings.TrimSpace(marker))
	text = strings.ReplaceAll(text, " ", "_")
	text = strings.ReplaceAll(text, "-", "_")
	switch text {
	case "", "default", "a_titan_rises", "a_titan_rises_to_nothing_left", "975b_to_98b4", QuestProgressionInitial975BTo98B4:
		return QuestProgressionInitial975BTo98B4
	default:
		return text
	}
}
