package changelog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func historyTestRepository(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	gitTest(t, dir, "init", "-b", "main")
	gitTest(t, dir, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "--allow-empty", "-m", "Base change")
	return dir, gitTest(t, dir, "rev-parse", "HEAD")
}

func writeHistoryConfig(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLinkedWorktreeHistoryWithoutGitExecutable(t *testing.T) {
	dir, base := historyTestRepository(t)
	linked := filepath.Join(t.TempDir(), "linked")
	gitTest(t, dir, "worktree", "add", "-b", "linked", linked)
	gitTest(t, linked, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "--allow-empty", "-m", "Linked change")
	head := gitTest(t, linked, "rev-parse", "HEAD")
	gitTest(t, dir, "pack-refs", "--all")
	gitTest(t, dir, "config", "extensions.worktreeConfig", "true")
	gitDir := gitTest(t, linked, "rev-parse", "--absolute-git-dir")
	commonConfig := filepath.Join(dir, ".git", "config")
	localConfig := filepath.Join(gitDir, "config.worktree")
	localText := "[core]\n bare = false\n[extensions]\n worktreeConfig = On\n"
	writeHistoryConfig(t, localConfig, localText)
	before, err := os.ReadFile(commonConfig)
	if err != nil {
		t.Fatal(err)
	}
	// History loading must work in runtime images without an installed Git.
	t.Setenv("PATH", t.TempDir())
	for path, want := range map[string]string{dir: base, linked: head, gitDir: head} {
		history, err := Load(path)
		if err != nil {
			t.Fatalf("load %s: %v", path, err)
		}
		if history.Revision() != want {
			t.Fatalf("load %s HEAD=%s, want %s", path, history.Revision(), want)
		}
		if want == head && !strings.Contains(history.Body(base, false), "* Linked change") {
			t.Fatal("missing linked commit or shared ancestry")
		}
	}
	after, err := os.ReadFile(commonConfig)
	if err != nil || string(after) != string(before) {
		t.Fatalf("common configuration changed: %v", err)
	}
	localBefore, err := os.ReadFile(localConfig)
	if err != nil || string(localBefore) != localText {
		t.Fatalf("worktree configuration changed: %v", err)
	}
	writeHistoryConfig(t, localConfig, "[extensions]\n refStorage = reftable\n")
	if _, err := Load(linked); err == nil {
		t.Fatal("linked worktree storage extension was ignored")
	}
	// A main-worktree configuration must not be applied to another worktree.
	writeHistoryConfig(t, localConfig, string(localBefore))
	writeHistoryConfig(t, filepath.Join(dir, ".git", "config.worktree"), "[extensions]\n refStorage = reftable\n")
	if _, err := Load(dir); err == nil {
		t.Fatal("main worktree configuration was ignored")
	}
	if _, err := Load(linked); err != nil {
		t.Fatalf("main worktree configuration leaked into linked worktree: %v", err)
	}
}

func TestHistoryStorageConfiguration(t *testing.T) {
	dir, head := historyTestRepository(t)
	configPath := filepath.Join(dir, ".git", "config")
	localPath := filepath.Join(dir, ".git", "config.worktree")
	for _, tc := range []struct {
		name, common, local string
		wantError           bool
	}{
		{"absent", "", "[core]\n repositoryFormatVersion = 99\n", false},
		{"false", "[extensions]\n worktreeConfig = false\n", "[core]\n repositoryFormatVersion = 99\n", false},
		{"empty false", "[extensions]\n worktreeConfig =\n", "[core]\n repositoryFormatVersion = 99\n", false},
		{"bare true", "[extensions]\n worktreeConfig\n", "[core]\n repositoryFormatVersion = 99\n", true},
		{"case true", "[Extensions]\n WorktreeConfig = YES\n", "[core]\n repositoryFormatVersion = 99\n", true},
		{"missing local", "[extensions]\n worktreeConfig = true\n", "", false},
		{"invalid boolean", "[extensions]\n worktreeConfig = sometimes\n", "", true},
		{"future cannot be hidden", "[core]\n repositoryFormatVersion = 99\n[extensions]\n worktreeConfig = true\n", "[core]\n repositoryFormatVersion = 0\n", true},
		{"malformed version", "[core]\n repositoryFormatVersion = banana\n", "", true},
		{"unknown cannot be hidden", "[extensions]\n worktreeConfig = true\n refStorage = reftable\n", "[extensions]\n refStorage = files\n", true},
		{"sha256", "[core]\n repositoryFormatVersion = 1\n[extensions]\n objectFormat = sha256\n", "", true},
		{"sha1 format zero", "[extensions]\n objectFormat = sha1\n", "", true},
		{"sha1 format one", "[core]\n repositoryFormatVersion = 1\n[extensions]\n objectFormat = sha1\n noop-v1 = true\n", "", false},
		{"noop", "[extensions]\n noop = true\n", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writeHistoryConfig(t, configPath, "[core]\n repositoryFormatVersion = 0\n"+tc.common)
			if tc.local == "" {
				if err := os.Remove(localPath); err != nil && !os.IsNotExist(err) {
					t.Fatal(err)
				}
			} else {
				writeHistoryConfig(t, localPath, tc.local)
			}
			history, err := Load(dir)
			if (err != nil) != tc.wantError {
				t.Fatalf("Load error = %v, want error %v", err, tc.wantError)
			}
			if err == nil && history.Revision() != head {
				t.Fatal("configuration changed history identity")
			}
		})
	}
}
