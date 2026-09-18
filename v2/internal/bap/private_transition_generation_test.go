package bap

import (
	"bytes"
	"testing"
)

func TestPrivatePreloadUsesLiveGeneration(t *testing.T) {
	for _, kind := range []string{"restoration", "warmind", "dark-within"} {
		s := &Session{activity: &activityInstance{kind: kind}}
		spec := s.privateTransitionSpec()
		for _, role := range []string{"primary", "source"} {
			name := spec.Prefix + role + "-preload"
			t.Run(name, func(t *testing.T) {
				f := loadSelectedAccountBurstFixtureForTest(t, name)
				checked := 0
				for _, row := range f.Responses {
					if row.RowKind != SAReplicateMembership {
						continue
					}
					r := newBubbleReader(row.Body)
					// Decode the native single-member prefix using its individual
					// fields, rather than repeating the production skip operation.
					if !r.bit() {
						t.Fatal("missing membership")
					}
					r.u(32)
					if r.u(32) != 1 {
						t.Fatal("not a single-member preload")
					}
					r.absent()
					if !r.bit() {
						t.Fatal("missing member delta")
					}
					r.absent()
					if !r.bit() {
						continue
					}
					readWorldReference(r)
					ref := readWorldReference(r)
					if !spec.reference(ref) || !r.bit() {
						continue
					}
					position := r.BitOffset()
					r.u(8)
					if r.err != nil {
						t.Fatal(r.err)
					}
					checked++
					original := append([]byte(nil), row.Body...)
					// O requested generations 3 then 5, but the fixture retained4.
					for _, flags := range []byte{0, 3, 5, 37, 255} {
						out := rewritePrivateTransitionFlags(row.Body, &flags, spec)
						if got := readMSBUintBits(out, position, 8); got != uint64(flags) {
							t.Fatalf("generation=%d want%d", got, flags)
						}
						want := append([]byte(nil), original...)
						writeMSBUintBits(want, position, 8, uint64(flags))
						if !bytes.Equal(out, want) || !bytes.Equal(row.Body, original) {
							t.Fatal("rewriter changed unrelated bits or mutated fixture")
						}
					}
					wrong := spec
					wrong.Hash++
					flags := byte(37)
					if !bytes.Equal(rewritePrivateTransitionFlags(original, &flags, wrong), original) ||
						!bytes.Equal(rewritePrivateTransitionFlags(original, nil, spec), original) {
						t.Fatal("rewrote unrelated destination or absent generation")
					}
				}
				if checked != 1 {
					t.Fatalf("checked%d native preload generations, want1", checked)
				}
			})
		}
	}
}
