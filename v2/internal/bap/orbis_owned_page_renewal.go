package bap

import (
	"context"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// The public-peer cache already serves self when SharedTower is active. The
// standalone Orbis investment stream needs the same full pages when the client
// unsubscribes during idle cleanup and later re-subscribes to its own account.
func (s *Session) orbisOwnedPageRequest(payload []byte) (ResourceSubscriptionRequest, bool) {
	if s.role != "main" || s.server == nil || s.server.Store == nil || s.server.SharedTower ||
		s.activityBuild() != bapwire.ClientBuildOrbis56578 {
		return ResourceSubscriptionRequest{}, false
	}
	request, err := ParseResourceSubscriptionRequest(payload)
	kind := uint32(request.ParentKind)
	return request, err == nil && request.ParentKey != 0 &&
		(kind == ResourceParentWorld || kind == ResourceParentCompactActivity)
}

// Called under resourcePublishMu. The database's selected character can outlive
// the native selection, so refuse it during the explicit Change Character gap.
func (s *Session) orbisOwnedPageCharacter(ctx context.Context, request ResourceSubscriptionRequest) (string, error) {
	s.mu.Lock()
	selected := s.ackGateResourcesSent && !s.resourceActivity.CharacterDeselected
	s.mu.Unlock()
	if !selected || s.closed.Load() {
		return "", nil
	}
	account, character, err := s.server.selectedAccount(ctx)
	if err != nil {
		return "", err
	}
	key, err := parseHexUint64(account.ParentKeyHex)
	if err != nil || key != request.ParentKey {
		return "", err
	}
	return character.ID, nil
}

func (s *Session) releaseOrbisOwnedPage(ctx context.Context, payload []byte) (bool, error) {
	request, ok := s.orbisOwnedPageRequest(payload)
	if !ok {
		return false, nil
	}
	s.resourcePublishMu.Lock()
	defer s.resourcePublishMu.Unlock()
	character, err := s.orbisOwnedPageCharacter(ctx, request)
	if err != nil || character == "" {
		return false, err
	}
	// The live self-account stream keeps its resource sequence through a page
	// refresh. A foreign peer unsubscription retires a separate sequence owner.
	s.orbisOwnedPageReleases[request.ParentKind] = character
	return true, nil
}

func (s *Session) renewOrbisOwnedPage(ctx context.Context, payload []byte) (bool, error) {
	request, ok := s.orbisOwnedPageRequest(payload)
	if !ok {
		return false, nil
	}
	s.resourcePublishMu.Lock()
	defer s.resourcePublishMu.Unlock()
	if s.orbisOwnedPageReleases[request.ParentKind] == "" {
		return false, nil
	}
	character, err := s.orbisOwnedPageCharacter(ctx, request)
	if err != nil || character == "" || s.orbisOwnedPageReleases[request.ParentKind] != character {
		return false, err
	}
	// Director intent can survive the world socket's departure. The full public
	// card represents the actual admitted service, or Orbit after it has left.
	list, err := s.characterSessionResourceList(ctx, character, s.publicActivityIndex())
	if err != nil {
		return true, err
	}
	for _, page := range list.Parents {
		if page.Type == uint32(request.ParentKind) && page.Key == request.ParentKey {
			messages, err := s.ownedResourceMessages(ctx, ResourceList{Parents: []ResourceParent{page}})
			if err != nil {
				return true, err
			}
			if err := s.enqueueBatchAndWait(ctx, messages); err != nil {
				return true, err
			}
			s.orbisOwnedPageReleases[request.ParentKind] = ""
			return true, nil
		}
	}
	return false, nil
}
