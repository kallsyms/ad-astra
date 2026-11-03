package game_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Film retirement is a trusted adapter output: the bridge has already checked
// owned playback, the matching native sensor, retirement and its whole write.
// These tests cover the canonical script continuation, not that producer or
// native playhead continuity. City Arrival's empty script has no such boundary.
type solvabilityFilm struct {
	kind, scene, film, retired string
}

var solvabilitySingleFilms = []solvabilityFilm{
	{"speaker", "entry", "speaker", "speaker.movie.retired"},
	{"key-awaits", "queen", "queen", "key-awaits.movie.retired"},
	{"heroes-return", "end", "end", "heroes-return.movie.retired"},
	{"hangar-stakes", "hangar", "hangar", "hangar.movie.retired"},
}

func solvabilityRegisteredDefinition(t *testing.T, kind string) game.Definition {
	t.Helper()
	inventory, err := bap.OfflineMissionInventory()
	if err != nil {
		t.Fatal(err)
	}
	var found []game.Definition
	for _, entry := range inventory {
		if entry.Kind == kind {
			found = append(found, entry.Definition)
		}
	}
	if len(found) != 1 {
		t.Fatalf("registered %s policies=%d, want one exact canonical policy", kind, len(found))
	}
	return found[0]
}

func solvabilityCommandCount(run *game.Instance, kind, objective string) int {
	count := 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == kind && (objective == "" || command.Objective == objective) {
			count++
		}
	}
	return count
}

func solvabilityFilmTerminal(t *testing.T, trial *offlinePrimaryTrial, films int) {
	t.Helper()
	trial.phase("postgame")
	if solvabilityCommandCount(trial.run, "cinematic.activate", "") != films ||
		solvabilityCommandCount(trial.run, "objective.activate", "postgame") != 1 {
		t.Fatal("retirement did not release exactly the declared films and terminal lifetime", trial.run.Snapshot())
	}
	if trial.commandCount("activity.complete") != 0 || trial.commandCount("activity.results") != 0 {
		t.Fatal("film script manufactured a generic completion/results boundary")
	}
}

func TestMissionSolvabilitySingleFilmsColdOwnedRetirement(t *testing.T) {
	for _, film := range solvabilitySingleFilms {
		t.Run(film.kind, func(t *testing.T) {
			trial := newOfflinePrimaryTrial(t, solvabilityRegisteredDefinition(t, film.kind))
			trial.send("activity.created", nil)
			trial.send(film.retired, map[string]any{"id": film.film, "serial": 1})
			trial.phase("loading")
			trial.send("activity.ready", nil)
			trial.phase("movie")
			for _, input := range []map[string]any{
				{"id": "foreign"}, {"id": film.scene, "epoch": -1},
				{"id": film.scene, "observationEpoch": -1},
			} {
				trial.send("strike.scene.ready", input)
			}
			if trial.commandCount("cinematic.activate") != 0 {
				t.Fatal("unadmitted scene requested a film")
			}
			trial.send("strike.scene.ready", map[string]any{"id": film.scene})
			if solvabilityCommandCount(trial.run, "cinematic.activate", film.film) != 1 ||
				solvabilityCommandCount(trial.run, "objective.activate", "postgame") != 0 {
				t.Fatal("scene did not request exactly its film, or completed before retirement")
			}
			trial.send("mission.countdown.elapsed", nil)
			trial.phase("movie")
			trial.send(film.retired, map[string]any{"id": film.film, "serial": 2})
			trial.send(film.retired, map[string]any{"id": film.film, "serial": 2})
			trial.send("mission.countdown.elapsed", nil)
			solvabilityFilmTerminal(t, trial, 1)
		})
	}
}

func TestMissionSolvabilityAwokenColdRequiresBothOrderedRetirements(t *testing.T) {
	trial := newOfflinePrimaryTrial(t, solvabilityRegisteredDefinition(t, "awoken"))
	trial.send("activity.created", nil)
	trial.send("awoken.first.retired", map[string]any{"id": "first", "serial": 1})
	trial.send("awoken.second.retired", map[string]any{"id": "second", "serial": 2})
	trial.phase("loading")
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "first", "epoch": -1})
	if trial.commandCount("cinematic.activate") != 0 {
		t.Fatal("old admission requested the first film")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "first"})
	trial.send("awoken.second.retired", map[string]any{"id": "second", "serial": 3})
	trial.phase("first-film")
	if solvabilityCommandCount(trial.run, "objective.activate", "postgame") != 0 {
		t.Fatal("second film bypassed the first owned retirement")
	}
	trial.send("awoken.first.retired", map[string]any{"id": "first", "serial": 4})
	trial.phase("second-film")
	trial.send("awoken.first.retired", map[string]any{"id": "first", "serial": 4})
	if trial.commandCount("cinematic.activate") != 2 ||
		solvabilityCommandCount(trial.run, "objective.activate", "postgame") != 0 {
		t.Fatal("first retirement repeated a film or published premature postgame")
	}
	trial.send("awoken.second.retired", map[string]any{"id": "second", "serial": 5})
	trial.send("awoken.second.retired", map[string]any{"id": "second", "serial": 5})
	solvabilityFilmTerminal(t, trial, 2)
}

func TestMissionSolvabilityFilmEarnedReopenAndObservationReplacement(t *testing.T) {
	for _, kind := range []string{"speaker", "key-awaits", "heroes-return", "hangar-stakes", "awoken"} {
		t.Run(kind, func(t *testing.T) {
			definition := solvabilityRegisteredDefinition(t, kind)
			store := &definitionStore{}
			open := func() *game.Instance {
				t.Helper()
				run, err := game.OpenDefinitionWithClock(t.Context(), t.Name(), "offline-owner", definition, store,
					func() time.Time { return time.UnixMilli(1700000000000) })
				if err != nil {
					t.Fatal(err)
				}
				return run
			}
			trial := &offlinePrimaryTrial{t: t, run: open()}
			trial.send("activity.created", nil)
			trial.send("activity.ready", nil)
			scene, film, retired := "first", "first", "awoken.first.retired"
			for _, candidate := range solvabilitySingleFilms {
				if candidate.kind == kind {
					scene, film, retired = candidate.scene, candidate.film, candidate.retired
				}
			}
			trial.send("strike.scene.ready", map[string]any{"id": scene})
			films := 1
			if kind == "awoken" {
				trial.send(retired, map[string]any{"id": film, "serial": 1})
				trial.phase("second-film")
				film, retired, films = "second", "awoken.second.retired", 2
			}
			before := trial.run.Snapshot()
			trial.run = open()
			if !reflect.DeepEqual(before, trial.run.Snapshot()) {
				t.Fatal("earned reopen changed film phase, pending identity or receipts")
			}
			trial.send("strike.observation.restarted", nil)
			// The bridge retains its exact film across manager replacement; this
			// refresh grants no extra Started/playback/retirement evidence.
			beforeRefresh := trial.run.Snapshot()
			trial.send("strike.scene.ready", map[string]any{"id": scene, "observationEpoch": before.State["observationEpoch"]})
			if !reflect.DeepEqual(beforeRefresh.State, trial.run.Snapshot().State) {
				t.Fatal("old observation scope changed replacement film state")
			}
			trial.send("strike.scene.ready", map[string]any{"id": scene})
			if solvabilityCommandCount(trial.run, "objective.activate", "postgame") != 0 {
				t.Fatal("reopen/readmission fabricated retirement")
			}
			trial.send(retired, map[string]any{"id": film, "serial": 2})
			trial.send(retired, map[string]any{"id": film, "serial": 2})
			// A one-film scene refresh may re-request its same named film;
			// native bridge ownership, rather than this command count, suppresses
			// duplicate playback. Awoken already earned its first retirement.
			if kind != "awoken" {
				films++
			}
			solvabilityFilmTerminal(t, trial, films)
			before = trial.run.Snapshot()
			trial.run = open()
			if !reflect.DeepEqual(before, trial.run.Snapshot()) {
				t.Fatal("terminal film state changed across durable reopen")
			}
			trial.send(retired, map[string]any{"id": film, "serial": 2})
			solvabilityFilmTerminal(t, trial, films)
		})
	}
}
