package app

import "strings"

// DefaultConfig supplies CLI defaults. Run's zero-Config compatibility fills
// only historically required fields; optional empty listeners/features stay off.
func DefaultConfig() Config {
	return Config{
		DBPath:                ".d1/v2/server.sqlite",
		HTTPAddr:              "127.0.0.1:8080",
		HTTPSAddr:             "127.0.0.1:8443",
		BAPMainAddr:           "127.0.0.1:10000",
		BAPActivityAddr:       "127.0.0.1:30001",
		STUNAddrs:             "127.0.0.2:3478,127.0.0.2:3074",
		Seed:                  "none",
		ContentVersion:        "d1-v2-local",
		ChangelogGitDir:       ".",
		MetricsAddr:           "127.0.0.1:9091",
		TraceDir:              ".d1/v2/traces",
		RPCNServiceID:         "UP0002-BLUS31181_00",
		WorldPopulationBudget: 16,
	}
}

func (cfg Config) withDefaults() Config {
	defaults := DefaultConfig()
	for _, field := range []struct {
		value    *string
		fallback string
	}{
		{&cfg.DBPath, defaults.DBPath}, {&cfg.HTTPAddr, defaults.HTTPAddr},
		{&cfg.HTTPSAddr, defaults.HTTPSAddr}, {&cfg.BAPMainAddr, defaults.BAPMainAddr},
		{&cfg.BAPActivityAddr, defaults.BAPActivityAddr}, {&cfg.STUNAddrs, defaults.STUNAddrs},
		{&cfg.Seed, defaults.Seed}, {&cfg.ContentVersion, defaults.ContentVersion},
	} {
		if *field.value == "" {
			*field.value = field.fallback
		}
	}
	if strings.EqualFold(strings.TrimSpace(cfg.BAPActivityAddr), "external") {
		// Advertise the normal handoff endpoint without owning its listener.
		cfg.BAPActivityAddr = ""
	}
	return cfg
}
