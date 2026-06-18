package bap

import (
	"context"
	"testing"
)

func TestParseInitResourceFixtureSpecs(t *testing.T) {
	specs, err := parseInitResourceFixtureSpecs("after-02be-first:one+two;phase=pre-director,names=pre;phase=director,names=three|four,context=0x2a,preserve_sequence=false")
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) != 3 {
		t.Fatalf("spec count = %d, want 3", len(specs))
	}
	if specs[0].phase != "after-02be-first" || len(specs[0].names) != 2 ||
		specs[0].names[0] != "one" || specs[0].names[1] != "two" ||
		!specs[0].preserveSequence {
		t.Fatalf("first spec = %+v", specs[0])
	}
	if specs[1].phase != "before-director" || len(specs[1].names) != 1 ||
		specs[1].names[0] != "pre" || !specs[1].preserveSequence {
		t.Fatalf("second spec = %+v", specs[1])
	}
	if specs[2].phase != "director" || len(specs[2].names) != 2 ||
		specs[2].names[0] != "three" || specs[2].names[1] != "four" ||
		specs[2].context == nil || *specs[2].context != 0x2a ||
		specs[2].preserveSequence {
		t.Fatalf("third spec = %+v", specs[2])
	}
}

func TestConfiguredInitResourceFixtureMessages(t *testing.T) {
	t.Setenv(initResourceFixturesEnv, "phase=after-02be-first,name=tower-solo-gold-generated-0x02be-first-resource,context=0x44,preserve_sequence=false")
	session := &Session{id: "test", nextResourceSequence: 0x99}
	messages, err := session.configuredInitResourceFixtureMessages(context.Background(), "02be-first")
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 1 {
		t.Fatalf("message count = %d, want 1", len(messages))
	}
	if messages[0].msgID != MsgResourceList || messages[0].context != 0x44 {
		t.Fatalf("message header = id %#x context %#x", messages[0].msgID, messages[0].context)
	}
	list, err := ParseResourceListPayload(messages[0].payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Parents) != 1 {
		t.Fatalf("parent count = %d, want 1", len(list.Parents))
	}
	if list.Parents[0].Sequence != 0x99 {
		t.Fatalf("rewritten sequence = %#x, want 0x99", list.Parents[0].Sequence)
	}
}
