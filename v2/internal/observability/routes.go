package observability

import (
	"net/http"
	"strings"

	"github.com/kallsyms/ad-astra/internal/httpcommon"
)

// Templates are an allowlist. Wildcards consume exactly one segment and are
// never copied into a label. Aliases share a metric series.
func match(path string, templates []string) string {
	p := strings.Split(strings.Trim(path, "/"), "/")
	for _, t := range templates {
		parts := strings.Split(strings.Trim(t, "/"), "/")
		if len(p) != len(parts) {
			continue
		}
		ok := true
		for i, v := range parts {
			if v != "*" && v != p[i] {
				ok = false
				break
			}
		}
		if ok {
			return t
		}
	}
	return "unmatched"
}

var authRoutes = []string{"/", "/account", "/inventory", "/inventory/api", "/assets/*", "/docs/", "/docs/openapi.json", "/register", "/login", "/logout", "/links/shadnet", "/links/bungie", "/oauth/bungie/callback", "/imports", "/imports/status", "/tokens", "/tokens/revoke", "/oauth/authorize", "/oauth/token", "/oauth/revoke", "/internal/introspect", "/internal/import", "/.well-known/oauth-authorization-server"}

func AuthRoute(r *http.Request) (string, string) { return "auth", match(r.URL.Path, authRoutes) }

var apiRoutes = []string{
	"/SearchDestinyPlayer/*/*", "/2/Account/*", "/2/Account/*/Summary", "/2/Account/*/Items", "/2/Account/*/Character/*", "/2/Account/*/Character/*/Inventory", "/2/Account/*/Character/*/Inventory/Summary", "/2/Account/*/Character/*/Inventory/*", "/2/Account/*/Character/*/Progression", "/2/Account/*/Character/*/Activities", "/2/MyAccount/Vault", "/2/MyAccount/Vault/Summary",
	"/EquipItem", "/EquipItems", "/TransferItem", "/PullFromPostmaster", "/SetLockState", "/SetQuestTrackedState",
}
var sandboxRoutes = []string{"/characters", "/items", "/quests", "/quests/progress", "/quests/vendor_actions", "/bounties", "/bounties/progress", "/item_received", "/quest_progression", "/last_destination", "/events", "/reload_scripts"}

func GameRoute(r *http.Request) (string, string) {
	p := r.URL.Path
	if strings.TrimPrefix(p, "/D1") == "/Platform/User/GetMembershipsForCurrentUser/" {
		return "api", "/User/GetMembershipsForCurrentUser"
	}
	for _, prefix := range []string{"/D1/Platform/Destiny", "/Platform/Destiny"} {
		if strings.HasPrefix(p, prefix+"/") {
			return "api", match(strings.TrimPrefix(p, prefix), apiRoutes)
		}
	}
	if strings.HasPrefix(p, "/Sandbox/") {
		return "sandbox", match(strings.TrimPrefix(p, "/Sandbox"), sandboxRoutes)
	}
	if strings.HasPrefix(p, "/AdAstra/") {
		return "api", match(p, []string{"/AdAstra/Authorize", "/AdAstra/Callback", "/AdAstra/Import"})
	}
	// These prefixes are owned by API/disabled-debug handlers in the serving mux,
	// even when their suffix resembles a game endpoint.
	if strings.HasPrefix(p, "/Platform/User/") || strings.HasPrefix(p, "/D1/Platform/User/") {
		return "api", "unmatched"
	}
	if strings.HasPrefix(p, "/debug/") {
		return "game", "unmatched"
	}
	p = r.URL.EscapedPath()
	if p == "" {
		p = "/"
	}
	host := httpcommon.NormalizeHost(r.Host)
	switch {
	case p == "/2.0/oauth/token":
		return "game", "orbis_token"
	case p == "/orbis/content_manifest/m":
		return "game", "manifest"
	case httpcommon.IsContentManifestRequest(p), httpcommon.IsDemonwareAuthRequest(host, p):
		return "game", "unmatched"
	case httpcommon.IsSignOnRequest(host, p):
		return "game", "signon"
	default:
		return "game", httpcommon.FallbackRoute(p)
	}
}
