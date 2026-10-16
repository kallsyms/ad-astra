package game

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Definition is trusted server configuration, never supplied by a script or
// client. Names identify adapter-owned operations, not wire records. Adapters
// must resolve those names in the current activity/scene/lifetime themselves.
type Definition struct {
	Activity string
	// ActivityHash identifies the admitted Director variant. Zero preserves the
	// identity of legacy definitions that predate explicit variant binding.
	ActivityHash uint32
	Source       string
	Commands     []CommandCapability
}

// CommandCapability grants one operation on an exact set of names. Only
// activity.xp accepts an amount; its inclusive bounds must be within 1..250.
// There are no wildcard capabilities or arbitrary script-defined command types.
type CommandCapability struct {
	Type      string   `json:"type"`
	Names     []string `json:"names"`
	MinAmount int32    `json:"min_amount,omitempty"`
	MaxAmount int32    `json:"max_amount,omitempty"`
}

type commandKey struct{ kind, name string }
type commandAuthority map[commandKey]CommandCapability

func validName(name string) bool {
	if len(name) == 0 || len(name) > 192 {
		return false
	}
	for _, c := range name {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("_./:-", c)) {
			return false
		}
	}
	return true
}

func compileDefinition(d Definition) (commandAuthority, string, error) {
	if !validName(d.Activity) || d.Source == "" || len(d.Commands) > 256 {
		return nil, "", fmt.Errorf("invalid mission definition")
	}
	commands := make(commandAuthority)
	var canonical []CommandCapability
	for _, capability := range d.Commands {
		switch capability.Type {
		case "objective.activate", "objective.complete", "encounter.activate", "cinematic.activate", "activity.stats", "activity.complete", "activity.results", "guardian.effect", "strike.quest.credit":
			if capability.MinAmount != 0 || capability.MaxAmount != 0 {
				return nil, "", fmt.Errorf("command %q does not accept an amount", capability.Type)
			}
		case "activity.xp":
			if capability.MinAmount < 1 || capability.MaxAmount < capability.MinAmount || capability.MaxAmount > 250 {
				return nil, "", fmt.Errorf("invalid combat XP bounds")
			}
		default:
			return nil, "", fmt.Errorf("unknown command type %q", capability.Type)
		}
		if len(capability.Names) == 0 || len(capability.Names) > 1024 {
			return nil, "", fmt.Errorf("command names required")
		}
		for _, name := range capability.Names {
			key := commandKey{capability.Type, name}
			if !validName(name) {
				return nil, "", fmt.Errorf("invalid command name %q", name)
			}
			if _, exists := commands[key]; exists {
				return nil, "", fmt.Errorf("duplicate command capability %s/%s", capability.Type, name)
			}
			// Copy only immutable values; later caller mutations cannot expand a
			// running instance's authority or affect its identity hash.
			one := CommandCapability{Type: capability.Type, Names: []string{name}, MinAmount: capability.MinAmount, MaxAmount: capability.MaxAmount}
			commands[key] = one
			canonical = append(canonical, one)
			if len(commands) > 1024 {
				return nil, "", fmt.Errorf("mission capability limit exceeded")
			}
		}
	}
	sort.Slice(canonical, func(a, b int) bool {
		if canonical[a].Type == canonical[b].Type {
			return canonical[a].Names[0] < canonical[b].Names[0]
		}
		return canonical[a].Type < canonical[b].Type
	})
	b, err := json.Marshal(struct {
		Activity     string              `json:"activity"`
		Commands     []CommandCapability `json:"commands"`
		ActivityHash uint32              `json:"activity_hash,omitempty"`
	}{d.Activity, canonical, d.ActivityHash})
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(b)
	return commands, hex.EncodeToString(sum[:]), nil
}

func (a commandAuthority) validate(c Command) error {
	capability, ok := a[commandKey{c.Type, c.Objective}]
	if !ok {
		return fmt.Errorf("unsupported command %s/%s", c.Type, c.Objective)
	}
	if c.DeadlineUnixMilli < 0 || c.DeadlineUnixMilli > 9007199254740991 || (c.DeadlineUnixMilli != 0 && c.Type != "encounter.activate") {
		return fmt.Errorf("invalid command deadline")
	}
	if len(c.Participant) > 512 || (c.Participant != "" && c.Type != "activity.xp") {
		return fmt.Errorf("invalid command participant")
	}
	if c.Amount < capability.MinAmount || c.Amount > capability.MaxAmount {
		return fmt.Errorf("command amount outside capability bounds")
	}
	return nil
}
