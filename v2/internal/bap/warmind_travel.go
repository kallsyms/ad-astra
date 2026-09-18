package bap

import "fmt"

func init() {
	for name, def := range map[string]selectedAccountBurstDef{
		"warmind-terrestrial-primary-preload": {conn: 13, frameOrder: 58221, context: 345, responseFrameOrder: 58223},
		"warmind-terrestrial-primary-loaded":  {conn: 13, frameOrder: 58263, context: 349, responseFrameOrder: 58268},
		"warmind-terrestrial-primary-ready":   {conn: 13, frameOrder: 58318, context: 354, responseFrameOrder: 58321},
		"warmind-terrestrial-source-preload":  {conn: 16, frameOrder: 58219, context: 909, responseFrameOrder: 58227},
		"warmind-terrestrial-source-loaded":   {conn: 16, frameOrder: 58262, context: 942, responseFrameOrder: 58266},
		"warmind-terrestrial-source-ready":    {conn: 16, frameOrder: 58319, context: 996, responseFrameOrder: 58327},
		"warmind-terrestrial-primary-scene":   {conn: 13, frameOrder: 58386, context: 362, responseFrameOrder: 58400},
		"warmind-terrestrial-source-scene":    {conn: 16, frameOrder: 58392, context: 1030, responseFrameOrder: 58414},
	} {
		def.name, def.source = name, restorationFixtureSource
		selectedAccountFixtureDefs[name] = def
	}
	storyObjectiveRows["scene/warmind_mothyards"] = []storyProjectionRow{{1, 55641, 5213}}
	storyObjectiveRows["scene/warmind_shore"] = []storyProjectionRow{{1, 56603, 5179}}
	storyObjectiveRows["encounter.activate/warmind_guards_entrance"] = []storyProjectionRow{{1, 58883, 142}}
	storyObjectiveRows["encounter.activate/warmind_guards_room"] = []storyProjectionRow{{1, 58887, 72}, {1, 58890, 72}, {1, 58901, 72}}
}

func (s *Session) warmindScene(name string) ([]byte, error) {
	rows, err := loadStoryProjection()
	if err != nil {
		return nil, err
	}
	defs := storyObjectiveRows["scene/"+name]
	if len(defs) != 1 {
		return nil, fmt.Errorf("missing Warmind scene %s", name)
	}
	row := rows[defs[0]]
	row.Body = append([]byte(nil), row.Body...)
	row.Body, _, err = filterSensorRecords(row.Body, keepLiveMissionEffect)
	if err != nil {
		return nil, err
	}
	row = s.rewriteRestorationSharedState(s.rewriteSelectedAccountResponsesWithSetup([]SelectedAccountResponse{row}))[0]
	return row.Body, nil
}
