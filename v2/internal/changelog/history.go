// Package changelog reads the shipped Git commit graph without invoking Git or
// fetching objects. Runtime images contain commits only, never captured files.
package changelog

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
)

const (
	MaxBodyBytes      = 511
	MaxBodyCharacters = 269 // The client's second, wide-character buffer.
)

type entry struct {
	hash, subject string
	parents       []string
}

// History is an immutable startup snapshot, safe to share between sessions.
type History struct {
	revision string
	commits  []entry
	index    map[string]entry
}

func Load(path string) (*History, error) {
	r, err := git.PlainOpenWithOptions(path, &git.PlainOpenOptions{EnableDotGitCommonDir: true})
	if err != nil {
		return nil, err
	}
	head, err := r.Head()
	if err != nil {
		return nil, err
	}
	iter, err := r.Log(&git.LogOptions{From: head.Hash(), Order: git.LogOrderCommitterTime})
	if err != nil {
		return nil, err
	}
	defer iter.Close()
	h := &History{revision: head.Hash().String(), index: map[string]entry{}}
	err = iter.ForEach(func(c *object.Commit) error {
		// Commit subjects are untrusted display text, not markup or commands.
		subject, _, _ := strings.Cut(strings.TrimSpace(c.Message), "\n")
		subject = strings.Map(func(r rune) rune {
			if r > 0xffff {
				return '?'
			}
			if unicode.IsControl(r) {
				return ' '
			}
			return r
		}, strings.ToValidUTF8(subject, "?"))
		subject = strings.Join(strings.Fields(subject), " ")
		if subject == "" {
			subject = "(no commit message)"
		}
		e := entry{hash: c.Hash.String(), subject: subject}
		for _, p := range c.ParentHashes {
			e.parents = append(e.parents, p.String())
		}
		h.commits = append(h.commits, e)
		h.index[e.hash] = e
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("load complete commit history: %w", err)
	}
	return h, nil
}

func (h *History) Revision() string { return h.revision }

// Body welcomes first-time accounts, otherwise includes commits reachable from
// HEAD but not the acknowledged revision.
// Missing/pruned/divergent old revisions use explicitly labelled recent history.
func (h *History) Body(previous string, sandbox bool) string {
	if previous == h.revision {
		return ""
	}
	environment := "Live"
	if sandbox {
		environment = "Sandbox"
	}
	stamp := "Environment: " + environment + "\nServer commit: " + h.revision[:8]
	if previous == "" {
		return "Welcome Guardian.\n\n" + stamp
	}
	excluded := map[string]bool{}
	pending := []string{previous}
	for len(pending) > 0 {
		id := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if excluded[id] {
			continue
		}
		e, ok := h.index[id]
		if !ok {
			continue
		}
		excluded[id] = true
		pending = append(pending, e.parents...)
	}
	label := "Changes:"
	if previous != "" && !excluded[previous] {
		label = "Changes (recent history):"
	}
	body := stamp + "\n\n" + label
	for _, e := range h.commits {
		if excluded[e.hash] {
			continue
		}
		body += "\n* " + e.subject
		if len(body) > MaxBodyBytes || utf8.RuneCountInString(body) > MaxBodyCharacters {
			return truncate(body)
		}
	}
	return body
}

func truncate(s string) string {
	const ellipsis = "..."
	var b strings.Builder
	chars := 0
	for _, r := range s {
		if b.Len()+utf8.RuneLen(r) > MaxBodyBytes-len(ellipsis) || chars >= MaxBodyCharacters-len(ellipsis) {
			break
		}
		b.WriteRune(r)
		chars++
	}
	return strings.TrimRight(b.String(), " \n") + ellipsis
}
