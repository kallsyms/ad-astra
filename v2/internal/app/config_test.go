package app

import "testing"

func TestConfigDefaultsPreserveDisabledAndExternalOptions(t *testing.T) {
	zero := (Config{}).withDefaults()
	if zero.DBPath != DefaultConfig().DBPath || zero.BAPActivityAddr != DefaultConfig().BAPActivityAddr {
		t.Fatal("zero config lost required listener/database defaults")
	}
	if zero.MetricsAddr != "" || zero.ChangelogGitDir != "" || zero.WorldUDPAddrs != "" || zero.TraceDir != "" || zero.WorldPopulationBudget != 0 {
		t.Fatal("zero config enabled optional services")
	}
	cfg := DefaultConfig()
	cfg.MetricsAddr, cfg.ChangelogGitDir, cfg.TraceDir = "", "", ""
	cfg.BAPActivityAddr, cfg.HTTPAddr, cfg.DBPath = " ExTeRnAl ", "127.0.0.1:9191", "custom.sqlite"
	cfg.WorldPopulationBudget = 0
	cfg = cfg.withDefaults()
	if cfg.BAPActivityAddr != "" || cfg.HTTPAddr != "127.0.0.1:9191" || cfg.DBPath != "custom.sqlite" || cfg.MetricsAddr != "" || cfg.ChangelogGitDir != "" || cfg.TraceDir != "" || cfg.WorldPopulationBudget != 0 {
		t.Fatal("explicit configuration was replaced")
	}
}
