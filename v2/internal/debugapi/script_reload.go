package debugapi

import (
	"log/slog"
	"net/http"
)

// ReloadScriptsOperation reloads mission scripts in every live instance, not
// only the caller's; embedders must gate it as a development-only operation.
const ReloadScriptsOperation = "reload_scripts"

func (s *Server) scriptReloader() ScriptReloader {
	if s.Reloader != nil {
		return s.Reloader
	}
	if reloader, ok := s.Dispatcher.(ScriptReloader); ok {
		return reloader
	}
	return nil
}

func (s *Server) handleReloadScripts(w http.ResponseWriter, r *http.Request) {
	reloader := s.scriptReloader()
	if reloader == nil {
		s.writeJSON(w, http.StatusNotImplemented, map[string]any{
			"error": "mission script reloader is not configured",
		})
		return
	}
	report, err := reloader.ReloadMissionScripts(r.Context())
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	slog.Info("debug reload_scripts completed",
		"checked", report.Checked,
		"reloaded", report.Reloaded,
		"unchanged", report.Unchanged,
		"failed", report.Failed)
	s.writeJSON(w, http.StatusOK, report)
}
