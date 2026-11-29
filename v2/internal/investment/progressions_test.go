package investment

import "testing"

func TestPackageProgressionRankBoundaries(t *testing.T) {
	level, _ := ProgressionByHash(1716568313)
	if rank, progress, next := level.Rank(0); rank != 1 || progress != 0 || next != 900 {
		t.Fatal(rank, progress, next)
	}
	if rank, progress, next := level.Rank(900); rank != 2 || progress != 0 || next != 4100 {
		t.Fatal(rank, progress, next)
	}
	vanguard, _ := ProgressionByHash(3233510749)
	if rank, progress, next := vanguard.Rank(13000); rank != 5 || progress != 2000 || next != 2500 {
		t.Fatal(rank, progress, next)
	}
	if rank, progress, next := level.Rank(-50); rank != 1 || progress != 0 || next != 900 {
		t.Fatalf("negative total was not clamped: rank=%d progress=%d next=%d", rank, progress, next)
	}
	if rank, progress, next := vanguard.Rank(-1); rank != 0 || progress != 0 || next <= 0 {
		t.Fatalf("negative vanguard total was not clamped: rank=%d progress=%d next=%d", rank, progress, next)
	}
}

func TestQuestStepTransitionsByQuestHashMatchesFullCatalog(t *testing.T) {
	all := QuestStepTransitions()
	byQuest := make(map[uint32]int)
	for _, tr := range all {
		byQuest[tr.QuestHash]++
		got, ok := QuestStepTransitionByKind(tr.RawKind)
		if !ok || got.StepHash != tr.StepHash || got.QuestHash != tr.QuestHash {
			t.Fatalf("transition lookup mismatch for kind %d: %+v %v", tr.RawKind, got, ok)
		}
	}
	for questHash, wantCount := range byQuest {
		got := QuestStepTransitionsByQuestHash(questHash)
		if len(got) != wantCount {
			t.Fatalf("quest %d transitions=%d want %d", questHash, len(got), wantCount)
		}
		for _, tr := range got {
			if tr.QuestHash != questHash {
				t.Fatalf("quest %d returned mismatched transition %+v", questHash, tr)
			}
		}
	}
}
