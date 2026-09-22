package bap

// Direct bootstrap variants all start with the same profile and selected
// account records. Build those records per call; payloads are not shared state.
func researchDirectBootstrapPushes(tail []appPush) []appPush {
	pushes := []appPush{
		{bapID: 0x1b, payload: profileBufferPayload()},
		{bapID: 0x09, payload: selectedAccountPayloadWithIDs()},
	}
	return append(pushes, tail...)
}

// The activity/gate variants append these two records in this exact order.
func researchDirectActivityGatePushes(tail []appPush) []appPush {
	activityAndGate := []appPush{
		{bapID: 0x12d, payload: mode4ActivityPayload()},
		{bapID: 0x14, payload: compactNinePayload(0, 0)},
	}
	return researchDirectBootstrapPushes(append(activityAndGate, tail...))
}

// Keep each research followup group in its specified order. The caller's
// bootstrap builder returns a new slice for each request.
func appendResearchPushes(bootstrap []appPush, followups ...[]appPush) []appPush {
	for _, group := range followups {
		bootstrap = append(bootstrap, group...)
	}
	return bootstrap
}

// These opt-in research modes share the same clear-gate bootstrap. Each
// followup factory returns fresh payloads so one build cannot mutate another.
func appendMinimalResearchBootstrap(followups []appPush) []appPush {
	pushes := type4Class0MinBootstrapPushes(compactNinePayload(1, 0))
	return append(pushes, followups...)
}

func researchEarlyBootstrapFollowups(mode string) ([]appPush, bool) {
	switch mode {
	case stage20RouteBranchKeysEarlyPushMode:
		return splitStage20RouteBranchKeysFollowupPushes(), true
	case stage20PackageRowKeysEarlyPushMode:
		return splitStage20PackageRowKeysFollowupPushes(), true
	case stage20RouteRow2DKeysEarlyPushMode:
		return splitStage20RouteRow2DKeysFollowupPushes(), true
	case stage20RouteBits4C4ERouteBranchKeysRouteRow2DKeysMinEarlyPushMode:
		return type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DKeysMinFollowupPushes(), true
	case stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinEarlyPushMode:
		return type4Class0RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinFollowupPushes(), true
	case stage20RouteBits4C4ERouteRow2DMinSource7KeysEarlyPushMode:
		return type4Class0RouteBits4C4ERouteRow2DMinSource7KeysFollowupPushes(), true
	case stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7KeysEarlyPushMode:
		return type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7KeysFollowupPushes(), true
	case stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7MinKeysEarlyPushMode:
		return type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7MinKeysFollowupPushes(), true
	case stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyEarlyPushMode:
		return type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyFollowupPushes(), true
	case stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7RootSourceEarlyPushMode:
		return type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7RootSourceFollowupPushes(), true
	case stage20RouteBits4E4CRouteBranchKeysRouteRow2DKeysMinEarlyPushMode:
		return type4Class0RouteBits4E4CRouteBranchKeysRouteRow2DKeysMinFollowupPushes(), true
	default:
		return nil, false
	}
}

func researchSwitchBootstrapFollowups(mode string) ([]appPush, bool) {
	switch mode {
	case splitStage20Mode16ActivityPushMode:
		return mode16ActivityFollowupPushes(), true
	case splitStage20TupleActivityPushMode:
		return stage20TupleActivityFollowupPushes(), true
	case splitStage20BindGatePushMode:
		return stage20BindGateFollowupPushes(), true
	case splitStage20Key9PushMode:
		return type4Class0Key9FollowupPushes(), true
	case splitStage20BodyKey9PushMode:
		return type4Class0BodyKey9FollowupPushes(), true
	case splitStage20Key603bPushMode:
		return type4Class0Key603bFollowupPushes(), true
	case splitStage20Key6c81dc24PushMode:
		return type4Class0Key6c81dc24FollowupPushes(), true
	case splitStage20RouteBits4C4EPushMode:
		return type4Class0RouteBits4C4EFollowupPushes(), true
	case splitStage20RouteBits4E4CPushMode:
		return type4Class0RouteBits4E4CFollowupPushes(), true
	case splitStage20RouteBits4D4FPushMode:
		return type4Class0RouteBits4D4FFollowupPushes(), true
	case splitStage20RouteBits4C4ERouteRow2DKeysPushMode:
		return type4Class0RouteBits4C4ERouteRow2DKeysFollowupPushes(), true
	case splitStage20RouteBits4C4ERouteRow2DKeysMinPushMode:
		return type4Class0RouteBits4C4ERouteRow2DKeysMinFollowupPushes(), true
	case splitStage20RouteBits4C4EPackageRowKeysPushMode:
		return type4Class0RouteBits4C4EPackageRowKeysFollowupPushes(), true
	case splitStage20RouteBits4C4EPackageRowKeysRouteRow2DKeysMinPushMode:
		return type4Class0RouteBits4C4EPackageRowKeysRouteRow2DKeysMinFollowupPushes(), true
	case splitStage20RouteBits4C4ERouteBranchKeysRouteRow2DKeysMinPushMode:
		return type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DKeysMinFollowupPushes(), true
	case splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinPushMode:
		return type4Class0RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinFollowupPushes(), true
	case splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysPushMode:
		return type4Class0RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysFollowupPushes(), true
	case splitStage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysMinPushMode:
		return type4Class0RouteBits4C4ERouteAndPackageRowKeysRouteRow2DKeysMinRow4SourceKeysMinFollowupPushes(), true
	case splitStage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DKeysMinPushMode:
		return type4Class0RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DKeysMinFollowupPushes(), true
	case splitStage20RouteBits4C4ERouteRow2DMinSource7KeysPushMode:
		return type4Class0RouteBits4C4ERouteRow2DMinSource7KeysFollowupPushes(), true
	case splitStage20RouteBranchKeysPushMode:
		return splitStage20RouteBranchKeysFollowupPushes(), true
	case splitStage20PackageRowKeysPushMode:
		return splitStage20PackageRowKeysFollowupPushes(), true
	case splitStage20RouteRow2DKeysPushMode:
		return splitStage20RouteRow2DKeysFollowupPushes(), true
	case splitStage20Field3PushMode:
		return type4Class0Field3Stage20RequestFollowupPushes(), true
	case splitStage20Field3SiblingPushMode:
		return type4Class0Field3Stage20RequestSiblingFollowupPushes(), true
	case splitStage20Field3SiblingValuesPushMode:
		return type4Class0Field3Stage20RequestSiblingValuesFollowupPushes(), true
	case splitStage20Field3SiblingOnlyPushMode:
		return type4Class0Field3SiblingFollowupPushes(), true
	default:
		return nil, false
	}
}

// Research modes with fixed early responses are resolved after the parameterized
// field-3 mode and before the later parameterized split-stage modes.
func researchEarlyModePushes(mode string) ([]appPush, bool) {
	if followups, ok := researchEarlyBootstrapFollowups(mode); ok {
		return appendMinimalResearchBootstrap(followups), true
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyEarlyPushMode {
		return stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyEarlyPushes(), true
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyThen14BindPushMode {
		return appendResearchPushes(
			stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008KeyEarlyPushes(),
			stage20BindGateFollowupPushes(),
		), true
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyThen14BindPushMode {
		return appendResearchPushes(
			stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinActiveRow0008Link21KeyEarlyPushes(),
			stage20BindGateFollowupPushes(),
		), true
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushMode {
		return stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes(), true
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14BindPushMode {
		return appendResearchPushes(
			stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes(),
			stage20BindGateFollowupPushes(),
		), true
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode {
		return appendResearchPushes(
			stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes(),
			stage20ClearGateFollowupPushes(),
		), true
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode {
		return appendResearchPushes(
			stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes(),
			stage20ClearGateFollowupPushes(),
		), true
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushMode {
		return stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes(), true
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode {
		return appendResearchPushes(
			stage20RouteBits4C4ERouteBranchKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes(),
			stage20ClearGateFollowupPushes(),
		), true
	}
	if mode == stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushMode {
		return stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes(), true
	}
	if mode == stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode {
		return appendResearchPushes(
			stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes(),
			stage20ClearGateFollowupPushes(),
		), true
	}
	if mode == stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode {
		return appendResearchPushes(
			stage20RouteBits4C4ERouteAndPackageRowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes(),
			stage20ClearGateFollowupPushes(),
		), true
	}
	if mode == stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen14ClearPushMode {
		return appendResearchPushes(
			stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes(),
			stage20ClearGateFollowupPushes(),
		), true
	}
	if mode == stage20ActiveRow0008ProviderListSource7ChildrenProfileCompleteThen14ClearPushMode {
		return appendResearchPushes(
			stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes(),
			stage20ActiveRow0008ProviderListSource7ChildrenFollowupPushes(),
			stage20ClearGateFollowupPushes(),
		), true
	}
	if mode == stage20ActiveRow0008KeyProviderListSource7ChildrenProfileCompleteThen14ClearPushMode {
		return appendResearchPushes(
			stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes(),
			stage20ActiveRow0008KeyProviderListSource7ChildrenFollowupPushes(),
			stage20ClearGateFollowupPushes(),
		), true
	}
	if mode == stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteThen12DTupleThen14ClearPushMode {
		return appendResearchPushes(
			stage20RouteBits4C4ERouteAndPackageRowKeysSelectorTokensRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyProfileCompleteEarlyPushes(),
			stage20TupleActivityThenClearFollowupPushes(),
		), true
	}
	if mode == stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushMode {
		return stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes(), true
	}
	if mode == stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyThen14ClearPushMode {
		return appendResearchPushes(
			stage20RouteBits4C4ERouteAndPackage0ERowKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKeyEarlyPushes(),
			stage20ClearGateFollowupPushes(),
		), true
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14BindPushMode {
		return appendResearchPushes(
			stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfEarlyPushes(),
			stage20BindGateFollowupPushes(),
		), true
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfThen14InfPushMode {
		return appendResearchPushes(
			stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7ActiveRow0008Link21RootSourceKey14InfEarlyPushes(),
			stage20InfGateFollowupPushes(),
		), true
	}
	if mode == stage20RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7RootSource14InfEarlyPushMode {
		return appendResearchPushes(
			type4Class0MinBootstrapPushes(compactNinePayload(0, 0xffffffff)),
			type4Class0RouteBits4C4ERouteBranchKeysRouteRow2DMinSource7RootSourceFollowupPushes(),
		), true
	}
	return nil, false
}
