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
}
