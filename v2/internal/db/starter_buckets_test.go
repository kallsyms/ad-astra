package db

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestStarterBucketsMatchDefinitions(t *testing.T) {
	for _, class := range []string{"titan", "hunter", "warlock"} {
		for _, item := range starterLoadoutForClass(class) {
			d, ok := investment.APIItemByRawKind(uint16(item.RawBAPKind))
			if !ok {
				t.Fatalf("unknown starter %04x", item.RawBAPKind)
			}
			bucket := item.Bucket
			if bucket == "class_ability" {
				bucket = "subclass"
			}
			if d.BucketHash != investment.BucketHashes[bucket] {
				t.Fatalf("%s %s kind%04x belongs in %s", class, item.Bucket, item.RawBAPKind, investment.BucketName(d.BucketHash))
			}
		}
	}
}

func TestStarterSelectionDoesNotDependOnTemplateOrder(t *testing.T) {
	original := starterLoadoutTemplates
	want := map[string]map[string]starterLoadoutTemplate{}
	for _, class := range []string{"titan", "hunter", "warlock"} {
		want[class] = map[string]starterLoadoutTemplate{}
		for _, item := range starterLoadoutForClass(class) {
			want[class][item.Bucket] = item
		}
	}
	starterLoadoutTemplates = append([]starterLoadoutTemplate(nil), original...)
	defer func() { starterLoadoutTemplates = original }()
	for i, j := 0, len(starterLoadoutTemplates)-1; i < j; i, j = i+1, j-1 {
		starterLoadoutTemplates[i], starterLoadoutTemplates[j] = starterLoadoutTemplates[j], starterLoadoutTemplates[i]
	}
	for class, expected := range want {
		got := map[string]starterLoadoutTemplate{}
		for _, item := range starterLoadoutForClass(class) {
			got[item.Bucket] = item
		}
		if !reflect.DeepEqual(got, expected) {
			t.Fatalf("%s template order changed class selection", class)
		}
	}
}
