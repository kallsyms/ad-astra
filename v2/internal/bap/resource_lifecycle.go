package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func resourcePointer[T any](v T) *T { return &v }

func storedCharacterDisplay(c db.Character, progress [][3]int32, items []db.Item) bapwire.CharacterDisplay {
	emblem := int16(-1)
	for _, item := range items {
		if item.Container == "equipped" && item.Bucket == "emblem" {
			emblem = int16(uint16(item.RawBAPKind) ^ 0x8000)
		}
	}
	return bapwire.CharacterDisplay{
		LevelFraction: resourcePointer(storedLevelFraction(progress)),
		GrimoireScore: resourcePointer(int32(db.CharacterGrimoireScore(c))),
		Emblem:        &emblem,
	}
}

// CharacterSessionState is the caller-owned current activity and admission
// state. It carries no historical fixture, ordinal, or account credentials.
type CharacterSessionState struct {
	Build         bapwire.ClientBuild
	ActivityIndex int16
	Join          bapwire.PublicJoinState
}

// BuildCharacterSessionResources publishes the world and public compact pages
// for the current character. Their account links share one complete codec.
func BuildCharacterSessionResources(ctx context.Context, store *db.Store, characterID string, session CharacterSessionState) (ResourceList, error) {
	var list ResourceList
	if store == nil {
		return list, fmt.Errorf("nil resource store")
	}
	state, err := loadCharacterInvestmentState(ctx, store, characterID)
	if err != nil {
		return list, err
	}
	account, err := store.Account(ctx, state.Character.AccountID)
	if err != nil {
		return list, err
	}
	accountKey, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		return list, err
	}
	characterKey, err := parseHexUint64(state.Character.RuntimeKeyHex)
	if err != nil {
		return list, err
	}
	links := bapwire.AccountCharacterLinks{
		AccountKey: &accountKey, SelectedCharacter: &characterKey,
		ClanName: new([27]uint16), ClanTag: new([5]uint16),
	}
	progress := make([][3]int32, len(state.Progressions))
	for i, p := range state.Progressions {
		progress[i] = p.Values
	}
	display := storedCharacterDisplay(state.Character, progress, state.Items)
	if session.Build == bapwire.ClientBuildOrbis56578 {
		display = orbisCharacterDisplay(state)
	}
	compact := bapwire.CompactCharacterActivity{
		CharacterKey: &characterKey, ActivityIndex: &session.ActivityIndex,
		Class: resourcePointer(int8(characterIdentity(state.Character)[2])),
		Display: &bapwire.CharacterLevelDisplay{
			Level: resourcePointer(int32(state.Character.Level)),
			Light: resourcePointer(int32(state.Character.Light)), Display: &display,
		},
		Join: &session.Join,
	}
	compactBody, err := compact.MarshalForBuild(session.Build)
	if err != nil {
		return list, err
	}
	world, err := worldCharacterFromState(ctx, store, state, session.Build)
	if err != nil {
		return list, err
	}
	list.Parents = []ResourceParent{
		{Type: ResourceParentCompactActivity, Key: accountKey, Flags: 1, Children: []ResourceChild{
			{Token: BAP7BTokenType2Link, Key: accountKey, Body: links.Marshal()},
			{Token: compactActivityChecksum(session.Build), Key: characterKey, Body: compactBody},
		}},
		{Type: ResourceParentWorld, Key: accountKey, Flags: 1, Children: []ResourceChild{
			{Token: BAP7BTokenType0Link, Key: accountKey, Body: links.Marshal()}, world,
		}},
	}
	return list, nil
}

func (s *Session) sessionResourceMessages(ctx context.Context, characterID string) ([]outboundMessage, error) {
	if s.server == nil || s.server.Store == nil {
		return nil, nil
	}
	activity, _ := s.currentResourceActivity()
	list, err := s.characterSessionResourceList(ctx, characterID, activity.ActivityIndex)
	if err != nil {
		return nil, err
	}
	return s.ownedResourceMessages(ctx, list)
}

func (s *Session) characterSessionResourceList(ctx context.Context, characterID string, activityIndex int16) (ResourceList, error) {
	s.mu.Lock()
	publicState := append([]byte(nil), s.publicJoinState...)
	s.mu.Unlock()
	join := bapwire.PublicJoinState{}
	if len(publicState) > 0 {
		var err error
		join, err = bapwire.ParsePublicJoinState(publicState)
		if err != nil {
			return ResourceList{}, err
		}
	}
	return BuildCharacterSessionResources(ctx, s.server.Store, characterID,
		CharacterSessionState{Build: s.server.clientBuild, ActivityIndex: activityIndex, Join: join})
}

func (s *Session) ownedResourceMessages(ctx context.Context, list ResourceList) ([]outboundMessage, error) {
	messages := make([]outboundMessage, 0, len(list.Parents))
	for _, parent := range list.Parents {
		parent.Sequence = s.nextResourceSeqForParent(ctx, parent.Type, parent.Key, 1)
		payload, err := (ResourceList{Parents: []ResourceParent{parent}}).MarshalPayload()
		if err != nil {
			return nil, err
		}
		message := outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), payload)
		messages = append(messages, message)
	}
	return messages, nil
}
