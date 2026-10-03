package changelog

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-git/gcfg"
	"github.com/go-git/go-billy/v5"
	"github.com/go-git/go-billy/v5/osfs"
	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing/cache"
	format "github.com/go-git/go-git/v5/plumbing/format/config"
	"github.com/go-git/go-git/v5/storage"
	"github.com/go-git/go-git/v5/storage/filesystem"
	"github.com/go-git/go-git/v5/storage/filesystem/dotgit"
)

// go-git 5.19.2 rejects worktreeConfig and does not populate the typed format
// version/object format when reading config. Keep this compatibility adapter
// local to read-only history: validate raw storage settings, read the enabled
// per-worktree config, and acknowledge only extensions understood here. Revisit
// it when go-git supports these settings. Nothing rewrites repository files.
func openRepository(path string) (*git.Repository, error) {
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		if path == "~" {
			path = home
		} else {
			path = filepath.Join(home, strings.TrimPrefix(path, "~/"))
		}
	}
	root, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	gitDir := root // Bare repositories and direct .git paths.
	if info, err := os.Stat(filepath.Join(root, ".git")); err == nil {
		gitDir = filepath.Join(root, ".git")
		if !info.IsDir() {
			data, err := os.ReadFile(gitDir)
			if err != nil {
				return nil, err
			}
			line, _, _ := strings.Cut(string(data), "\n")
			if !strings.HasPrefix(line, "gitdir: ") {
				return nil, fmt.Errorf("invalid .git file: missing gitdir prefix")
			}
			gitDir, err = resolveGitPath(root, strings.TrimPrefix(line, "gitdir: "))
			if err != nil {
				return nil, err
			}
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	var commonFS billy.Filesystem
	commonDir := gitDir
	if data, err := os.ReadFile(filepath.Join(gitDir, "commondir")); err == nil {
		commonDir, err = resolveGitPath(gitDir, string(data))
		if err != nil {
			return nil, err
		}
		commonFS = osfs.New(commonDir)
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(commonDir, "config"))
	if err != nil {
		return nil, err
	}
	cfg, worktreeConfig, err := historyConfig(data)
	if err != nil {
		return nil, err
	}
	if worktreeConfig {
		// This is the individual gitdir, not the shared common directory.
		local, err := os.ReadFile(filepath.Join(gitDir, "config.worktree"))
		if err == nil {
			cfg, _, err = historyConfig(append(append(data, '\n'), local...))
		}
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	fs := dotgit.NewRepositoryFilesystem(osfs.New(gitDir), commonFS)
	store := filesystem.NewStorage(fs, cache.NewObjectLRUDefault())
	return git.Open(historyStorage{Storer: store, cfg: cfg}, nil)
}

func resolveGitPath(base, path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", fmt.Errorf("empty Git directory path")
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(base, path)
	}
	return path, nil
}

type historyStorage struct {
	storage.Storer
	cfg *config.Config
}

func (s historyStorage) Config() (*config.Config, error) { return s.cfg, nil }

func historyConfig(data []byte) (*config.Config, bool, error) {
	cfg, err := config.ReadConfig(bytes.NewReader(data))
	if err != nil {
		return nil, false, err
	}
	version := cfg.Raw.Section("core").Option("repositoryformatversion")
	switch version {
	case "", "0", "1":
	default:
		return nil, false, fmt.Errorf("%w: %q", git.ErrUnsupportedRepositoryFormatVersion, version)
	}
	cfg.Core.RepositoryFormatVersion = format.RepositoryFormatVersion(version)
	extensions := cfg.Raw.Section("extensions")
	var worktreeConfig bool
	// go-git's format decoder discards gcfg's valueless-boolean marker. Git
	// treats a bare key as true but an explicit empty value as false.
	err = gcfg.ReadWithCallback(bytes.NewReader(data), func(section, subsection, key, value string, valueless bool) error {
		if !strings.EqualFold(section, "extensions") || subsection != "" || !strings.EqualFold(key, "worktreeconfig") {
			return nil
		}
		if valueless {
			value = "true"
		}
		switch strings.ToLower(value) {
		case "true", "yes", "on", "1":
			worktreeConfig = true
		case "false", "no", "off", "0", "":
			worktreeConfig = false
		default:
			return fmt.Errorf("invalid extensions.worktreeConfig boolean %q", value)
		}
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	for _, option := range extensions.Options {
		switch strings.ToLower(option.Key) {
		case "worktreeconfig":
		case "objectformat":
			if version != "1" || strings.ToLower(option.Value) != "sha1" {
				return nil, false, fmt.Errorf("unsupported Git object format %q for version %q", option.Value, version)
			}
		case "noop":
		case "noop-v1":
			if version != "1" {
				return nil, false, git.ErrUnsupportedExtensionRepositoryFormatVersion
			}
		default:
			return nil, false, fmt.Errorf("%w: %s", git.ErrUnknownExtension, option.Key)
		}
	}
	extensions.RemoveOption("worktreeconfig")
	extensions.RemoveOption("objectformat")
	return cfg, worktreeConfig, nil
}
