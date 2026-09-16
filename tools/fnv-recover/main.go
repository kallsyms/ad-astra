// fnv-recover inventories 32-bit literals and searches a QuickTag wordlist.
// Matches are preimages, not proof of the original name: 32-bit collisions
// become common when testing large combinatorial dictionaries.
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const basis uint32 = 0x811c9dc5
const prime uint32 = 0x01000193
const inversePrime uint32 = 0x359c449b

func hash(s string, a bool) uint32 { return extend(basis, s, a) }
func extend(h uint32, s string, a bool) uint32 {
	for i := 0; i < len(s); i++ {
		if a {
			h = (h ^ uint32(s[i])) * prime
		} else {
			h = h*prime ^ uint32(s[i])
		}
	}
	return h
}
func reverse(h uint32, suffix string) uint32 {
	for i := len(suffix) - 1; i >= 0; i-- {
		h = (h ^ uint32(suffix[i])) * inversePrime
	}
	return h
}

type location struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Kind string `json:"kind"`
}
type match struct {
	Name      string `json:"name"`
	Algorithm string `json:"algorithm"`
	Method    string `json:"method"`
}
type target struct {
	Hash      string     `json:"hash"`
	Locations []location `json:"locations"`
	Matches   []match    `json:"matches"`
}
type report struct {
	WordlistSHA256 string            `json:"wordlist_sha256"`
	Arguments      []string          `json:"arguments"`
	WordlistLines  int               `json:"wordlist_lines"`
	TokenCount     int               `json:"token_count"`
	Searches       map[string]uint64 `json:"candidate_counts"`
	Targets        []*target         `json:"targets"`
}

var identifier = regexp.MustCompile(`^[a-z][a-z0-9_]{0,127}$`)
var hashString = regexp.MustCompile(`^(?:0x)?[0-9a-fA-F]{8}$`)

func inventory(roots []string) (map[uint32]*target, error) {
	out := map[uint32]*target{}
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			fs := token.NewFileSet()
			f, err := parser.ParseFile(fs, path, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(f, func(n ast.Node) bool {
				lit, ok := n.(*ast.BasicLit)
				if !ok {
					return true
				}
				var value uint64
				var err error
				kind := "integer"
				switch lit.Kind {
				case token.INT:
					value, err = strconv.ParseUint(lit.Value, 0, 64)
				case token.STRING:
					s, e := strconv.Unquote(lit.Value)
					if e != nil || !hashString.MatchString(s) {
						return true
					}
					value, err = strconv.ParseUint(strings.TrimPrefix(s, "0x"), 16, 32)
					kind = "hex-string"
				default:
					return true
				}
				if err != nil || value < 0x00010000 || value > 0xffffffff {
					return true
				}
				h := uint32(value)
				if out[h] == nil {
					out[h] = &target{Hash: fmt.Sprintf("0x%08x", h), Matches: []match{}}
				}
				out[h].Locations = append(out[h].Locations, location{filepath.ToSlash(path), fs.Position(lit.Pos()).Line, kind})
				return true
			})
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func add(targets map[uint32]*target, h uint32, name, algorithm, method string) {
	t := targets[h]
	if t == nil {
		return
	}
	for _, m := range t.Matches {
		if m.Name == name && m.Algorithm == algorithm {
			return
		}
	}
	t.Matches = append(t.Matches, match{name, algorithm, method})
}

func dictionary(r io.Reader, targets map[uint32]*target, counts map[string]int) (int, error) {
	scan := bufio.NewScanner(r)
	scan.Buffer(make([]byte, 65536), 4*1024*1024)
	n := 0
	for scan.Scan() {
		s := scan.Text()
		n++
		add(targets, hash(s, false), s, "fnv1", "wordlist")
		add(targets, hash(s, true), s, "fnv1a", "wordlist")
		lower := strings.ToLower(s)
		if lower != s {
			add(targets, hash(lower, false), lower, "fnv1", "lowercase")
		}
		if !identifier.MatchString(lower) {
			continue
		}
		parts := strings.Split(lower, "_")
		for i, p := range parts {
			if p == "" {
				continue
			}
			counts[p]++
			// Existing contiguous components also expose names embedded in paths
			// such as activity_earth_cosmo_patrol without inventing word order.
			for j := i + 1; j <= len(parts); j++ {
				name := strings.Join(parts[i:j], "_")
				add(targets, hash(name, false), name, "fnv1", "underscore-fragment")
			}
		}
	}
	return n, scan.Err()
}

func vocabulary(counts map[string]int, limit int) []string {
	words := make([]string, 0, len(counts))
	for w := range counts {
		words = append(words, w)
	}
	sort.Slice(words, func(i, j int) bool {
		if counts[words[i]] != counts[words[j]] {
			return counts[words[i]] > counts[words[j]]
		}
		return words[i] < words[j]
	})
	if limit > 0 && len(words) > limit {
		words = words[:limit]
	}
	return words
}

// meet searches prefix[_prefix]_suffix by reversing the suffix from each
// target and looking up the intermediate state. Every collision in the prefix
// map is retained and every candidate is independently forward-hashed.
func meet(targets map[uint32]*target, words []string, triple bool, sep string) {
	left := map[uint32][]string{}
	put := func(s string) { h := hash(s+sep, false); left[h] = append(left[h], s) }
	for _, a := range words {
		if triple {
			for _, b := range words {
				put(a + sep + b)
			}
		} else {
			put(a)
		}
	}
	method := "token-pair"
	if triple {
		method = "token-triple"
	}
	for h := range targets {
		for _, suffix := range words {
			for _, prefix := range left[reverse(h, suffix)] {
				name := prefix + sep + suffix
				if hash(name, false) != h {
					panic("reverse FNV mismatch")
				}
				add(targets, h, name, "fnv1", method)
			}
		}
	}
}

// affixes searches prefix + whole dictionary entry + suffix. Reverse suffix
// lookup avoids multiplying the expensive dictionary scan by suffix count.
func affixes(r io.Reader, targets map[uint32]*target, prefixes, suffixes []string) error {
	type ending struct {
		hash   uint32
		suffix string
	}
	ends := map[uint32][]ending{}
	for h := range targets {
		for _, suffix := range suffixes {
			state := reverse(h, suffix)
			ends[state] = append(ends[state], ending{h, suffix})
		}
	}
	scan := bufio.NewScanner(r)
	scan.Buffer(make([]byte, 65536), 4*1024*1024)
	for scan.Scan() {
		s := scan.Text()
		for _, prefix := range prefixes {
			for _, e := range ends[extend(hash(prefix, false), s, false)] {
				name := prefix + s + e.suffix
				if hash(name, false) != e.hash {
					panic("affix FNV mismatch")
				}
				add(targets, e.hash, name, "fnv1", "wordlist-affixes")
			}
		}
	}
	return scan.Err()
}

func run() error {
	wordlist := flag.String("wordlist", "", "decompressed QuickTag wordlist (required)")
	roots := flag.String("roots", "cmd,internal,v2", "comma-separated Go source roots; excludes tests and comments")
	focus := flag.String("focus", "", "comma-separated hex targets for combinatorial searches (default all)")
	pairs := flag.Int("pairs", 0, "search pairs from the N most frequent underscore components; -1 uses all")
	triples := flag.Int("triples", 0, "search triples from the N most frequent components")
	separators := flag.String("separators", "_", "comma-separated separators for recombinations; an empty entry means concatenation")
	prefixes := flag.String("prefixes", "", "comma-separated prefixes for an additional full-wordlist FNV1 search")
	suffixes := flag.String("suffixes", "", "comma-separated suffixes for an additional full-wordlist FNV1 search")
	output := flag.String("out", "", "JSON output file (default stdout)")
	flag.Parse()
	if *wordlist == "" {
		return fmt.Errorf("-wordlist is required")
	}
	targets, err := inventory(strings.Split(*roots, ","))
	if err != nil {
		return err
	}
	f, err := os.Open(*wordlist)
	if err != nil {
		return err
	}
	defer f.Close()
	counts := map[string]int{}
	digest := sha256.New()
	lines, err := dictionary(io.TeeReader(f, digest), targets, counts)
	if err != nil {
		return err
	}
	r := report{WordlistSHA256: fmt.Sprintf("%x", digest.Sum(nil)), Arguments: os.Args[1:], WordlistLines: lines, TokenCount: len(counts), Searches: map[string]uint64{"wordlist_per_algorithm": uint64(lines)}}
	selected := targets
	if *focus != "" {
		selected = map[uint32]*target{}
		for _, s := range strings.Split(*focus, ",") {
			h, err := strconv.ParseUint(strings.TrimPrefix(s, "0x"), 16, 32)
			if err != nil {
				return err
			}
			if targets[uint32(h)] == nil {
				return fmt.Errorf("target %s not in source inventory", s)
			}
			selected[uint32(h)] = targets[uint32(h)]
		}
	}
	fmt.Fprintf(os.Stderr, "%d source values; %d wordlist lines; %d components; %d combinatorial targets\n", len(targets), lines, len(counts), len(selected))
	if *prefixes != "" || *suffixes != "" {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return err
		}
		ps, ss := strings.Split(*prefixes, ","), strings.Split(*suffixes, ",")
		if err := affixes(f, selected, ps, ss); err != nil {
			return err
		}
		r.Searches["wordlist_affixes"] = uint64(lines) * uint64(len(ps)) * uint64(len(ss))
	}
	for _, sep := range strings.Split(*separators, ",") {
		if *pairs != 0 {
			words := vocabulary(counts, *pairs)
			meet(selected, words, false, sep)
			r.Searches["pairs_sep="+sep] = uint64(len(words)) * uint64(len(words))
		}
		if *triples > 0 {
			words := vocabulary(counts, *triples)
			meet(selected, words, true, sep)
			r.Searches["triples_sep="+sep] = uint64(len(words)) * uint64(len(words)) * uint64(len(words))
		}
	}
	for _, t := range targets {
		sort.Slice(t.Matches, func(i, j int) bool {
			if t.Matches[i].Algorithm != t.Matches[j].Algorithm {
				return t.Matches[i].Algorithm < t.Matches[j].Algorithm
			}
			return t.Matches[i].Name < t.Matches[j].Name
		})
		r.Targets = append(r.Targets, t)
	}
	sort.Slice(r.Targets, func(i, j int) bool { return r.Targets[i].Hash < r.Targets[j].Hash })
	var out io.Writer = os.Stdout
	if *output != "" {
		f, err := os.Create(*output)
		if err != nil {
			return err
		}
		defer f.Close()
		out = f
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
