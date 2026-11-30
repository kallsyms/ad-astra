package bap

import (
	"testing"
	"time"
)

func TestWarsatObjectiveTimerPresentationAcrossInstalledSites(t *testing.T) {
	t.Parallel()
	sites, err := publicEventSites()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1700000000, 0)
	join := SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{HardwareID: [8]byte{1}, AccountKey: 7, CharacterKey: 11}}
	core := &selectedAccountCore{Join: join, Membership: initialSelectedAccountMembership(join)}
	for _, site := range sites {
		t.Run(site.id(), func(t *testing.T) {
			for _, phase := range []publicEventPhase{publicEventScheduled, publicEventDeploy, publicEventDefend, publicEventSuccess, publicEventFailure} {
				t.Run(string(phase), func(t *testing.T) {
					event := &patrolPublicEvent{Occurrence: 2, Phase: phase, Percent: 37, Deadline: now.Add(90 * time.Second).UnixMilli()}
					active := phase == publicEventDeploy || phase == publicEventDefend
					for _, phaseChanged := range []bool{false, true} {
						commands := site.commands(event, core, 777, now, phaseChanged, false)
						found := false
						for _, command := range commands {
							if command.controller != site.Objective {
								continue
							}
							objective, ok := command.state.(PlayerObjectiveState)
							if !ok || objective.ShowTimer == nil || *objective.ShowTimer != active {
								t.Fatal("objective timer request differs from active/terminal event phase", command.state)
							}
							wantPlayers := ObjectivePlayerMask(0)
							if active {
								wantPlayers = 1
							}
							if objective.PlayerMask == nil || *objective.PlayerMask != wantPlayers {
								t.Fatal("objective player selection differs from active/terminal phase", objective.PlayerMask)
							}
							found = true
							if objective.Timer == nil || objective.Timer.Running != active {
								t.Fatal("timer core differs from active/terminal event phase", objective.Timer)
							}
							if active && (objective.Timer.RemainingTicks != int32(90*time.Second/sensorClockTick) || objective.Timer.SampleTick != 777) {
								t.Fatal("presentation request changed the existing deadline sample", objective.Timer)
							}
						}
						if !found {
							t.Fatal("event did not publish its source-qualified objective")
						}
					}
				})
			}
		})
	}
}

func TestWarsatObjectiveRefreshKeepsDeadlineAndRequestsZeroAtExpiry(t *testing.T) {
	t.Parallel()
	sites, err := publicEventSites()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1700000000, 0)
	event := &patrolPublicEvent{Phase: publicEventDefend, Deadline: now.Add(90 * time.Second).UnixMilli()}
	for _, age := range []time.Duration{5 * time.Second, 90 * time.Second, 91 * time.Second} {
		commands := sites[0].commands(event, nil, 1000, now.Add(age), false, false)
		objective := commands[0].state.(PlayerObjectiveState)
		remaining := max(time.Duration(0), 90*time.Second-age)
		if objective.ShowTimer == nil || !*objective.ShowTimer || objective.Timer.RemainingTicks != int32(remaining/sensorClockTick) {
			t.Fatal("refresh hid the active timer or renewed its deadline", age, objective)
		}
		if event.Deadline != now.Add(90*time.Second).UnixMilli() {
			t.Fatal("presentation changed event policy deadline")
		}
	}
}
