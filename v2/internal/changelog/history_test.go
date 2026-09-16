package changelog

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func gitTest(t *testing.T, dir string, args ...string) string {
	t.Helper()
	c := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %s: %v", args, out, err)
	}
	return strings.TrimSpace(string(out))
}

func TestCommitRangesAndExport(t *testing.T) {
	dir := t.TempDir()
	gitTest(t, dir, "init", "-b", "main")
	gitTest(t, dir, "config", "user.name", "Test")
	gitTest(t, dir, "config", "user.email", "test@example.invalid")
	commit := func(msg string) string {
		gitTest(t, dir, "commit", "--allow-empty", "-m", msg)
		return gitTest(t, dir, "rev-parse", "HEAD")
	}
	base := commit("Old change")
	gitTest(t, dir, "checkout", "-b", "feature")
	commit("Feature change")
	gitTest(t, dir, "checkout", "main")
	commit("Main change")
	gitTest(t, dir, "merge", "--no-ff", "feature", "-m", "Merge feature")
	head := commit("Newest change\n\nNot a subject")
	// The exporter must preserve IDs/ancestry without copying source file objects.
	exported := filepath.Join(t.TempDir(), "history.git")
	c := exec.Command("python3", "../../../tools/export_git_history.py", exported, "--source", dir)
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("export: %s %v", out, err)
	}
	h, err := Load(exported)
	if err != nil {
		t.Fatal(err)
	}
	if h.Revision() != head {
		t.Fatal(h.Revision())
	}
	body := h.Body(base, false)
	for _, want := range []string{"Server commit: " + head[:8], "* Newest change", "* Feature change", "* Main change", "* Merge feature"} {
		if !strings.Contains(body, want) {
			t.Fatal(body)
		}
	}
	if strings.Contains(body, "Old change") || strings.Contains(body, "Not a subject") {
		t.Fatal(body)
	}
	if h.Body(head, false) != "" {
		t.Fatal("same revision repeated")
	}
	if !strings.Contains(h.Body(strings.Repeat("f", 40), false), "recent history") {
		t.Fatal("unknown revision not labelled")
	}
	for _, sandbox := range []bool{false, true} {
		environment := "Live"
		if sandbox {
			environment = "Sandbox"
		}
		want := "Welcome Guardian.\n\nEnvironment: " + environment + "\nServer commit: " + head[:8]
		if got := h.Body("", sandbox); got != want {
			t.Fatalf("first login: %q want %q", got, want)
		}
		if got := h.Body(base, sandbox); !strings.HasPrefix(got, "Environment: "+environment+"\nServer commit: "+head[:8]+"\n\nChanges:\n") {
			t.Fatal(got)
		}
	}
}

func TestBoundedUTF8AndDisplayText(t *testing.T) {
	for _, subject := range []string{strings.Repeat("a", 600), strings.Repeat("世", 300), strings.Repeat("😀", 200)} {
		dir := t.TempDir()
		gitTest(t, dir, "init")
		gitTest(t, dir, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "--allow-empty", "-m", subject)
		h, err := Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		body := h.Body(strings.Repeat("f", 40), true)
		if !utf8.ValidString(body) || len(body) > 511 || utf8.RuneCountInString(body) > 269 {
			t.Fatal("body exceeds client buffers", body)
		}
		if strings.Contains(body, "😀") {
			t.Fatal("non-BMP not normalized")
		}
		if subject[0] == 'a' && (!strings.HasSuffix(body, "...") || len(body) != 269) {
			t.Fatal("did not fill visible budget", body)
		}
		if strings.HasPrefix(subject, "世") && !strings.HasSuffix(body, "...") {
			t.Fatal("byte limit not truncated")
		}
	}
}
