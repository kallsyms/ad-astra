package observability_test

import (
	"context"
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/internal/signon"
	"github.com/kallsyms/ad-astra/v2/internal/destinyapi"
	d1http "github.com/kallsyms/ad-astra/v2/internal/http"
	"github.com/kallsyms/ad-astra/v2/internal/observability"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestActivitiesServingRouteHasBoundedMetricLabel(t *testing.T) {
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "activities.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	accountKey, err := strconv.ParseUint(account.ParentKeyHex, 16, 64)
	if err != nil {
		t.Fatal(err)
	}
	characterKey, err := strconv.ParseUint(character.RuntimeKeyHex, 16, 64)
	if err != nil {
		t.Fatal(err)
	}
	handler := &destinyapi.Server{Store: store}
	for _, prefix := range []string{"/Platform/Destiny", "/D1/Platform/Destiny"} {
		r := httptest.NewRequest("GET", fmt.Sprintf("%s/2/Account/%d/Character/%d/Activities/", prefix, accountKey, characterKey), nil)
		surface, route := observability.GameRoute(r)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != 200 || surface != "api" || route != "/2/Account/*/Character/*/Activities" {
			t.Fatalf("Activities response=%d label=%s/%s body=%s", w.Code, surface, route, w.Body.String())
		}
	}
}

func TestGameMetricRouteFollowsEscapedServingPathAndFallback(t *testing.T) {
	handler := d1http.New(d1http.Config{SignOn: signon.Options{ContentVersion: "test-version"}})
	for _, tc := range []struct {
		path, route, body string
		status            int
	}{
		{"/s%69gnon", "unmatched", `"status":"ok"`, 200},
		{"/retail/arbitrary", "unmatched", `"status":"ok"`, 200},
		{"/retail/content", "version", `"version":"test-version"`, 200},
		{"/upload-motd", "upload", "", 204},
	} {
		r := httptest.NewRequest("GET", tc.path, nil)
		r.Host = "example.test"
		_, route := observability.GameRoute(r)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if route != tc.route || w.Code != tc.status || !strings.Contains(w.Body.String(), tc.body) {
			t.Fatalf("%s: label=%s status=%d body=%s", tc.path, route, w.Code, w.Body.String())
		}
	}
}

func TestSandboxQuestVendorActionsRouteLabel(t *testing.T) {
	r := httptest.NewRequest("GET", "/Sandbox/quests/vendor_actions?character_id=titan&vendor=9", nil)
	surface, route := observability.GameRoute(r)
	if surface != "sandbox" || route != "/quests/vendor_actions" {
		t.Fatalf("got (%q, %q), want (\"sandbox\", \"/quests/vendor_actions\")", surface, route)
	}
}

func TestSandboxReloadScriptsRouteLabel(t *testing.T) {
	r := httptest.NewRequest("POST", "/Sandbox/reload_scripts", nil)
	surface, route := observability.GameRoute(r)
	if surface != "sandbox" || route != "/reload_scripts" {
		t.Fatalf("got (%q, %q), want (\"sandbox\", \"/reload_scripts\")", surface, route)
	}
}

func TestBungieImportRoutesHaveBoundedLabels(t *testing.T) {
	for _, path := range []string{"/links/bungie", "/oauth/bungie/callback", "/imports", "/imports/status", "/internal/import"} {
		_, label := observability.AuthRoute(httptest.NewRequest("GET", path+"?code=private", nil))
		if label != path {
			t.Errorf("auth path %s labelled %s", path, label)
		}
	}
	for _, tc := range []struct{ path, label string }{
		{"/AdAstra/Import/", "/AdAstra/Import"},
		{"/AdAstra/Import/some-private-id", "unmatched"},
	} {
		surface, label := observability.GameRoute(httptest.NewRequest("POST", tc.path, nil))
		if surface != "api" || label != tc.label {
			t.Errorf("game path %s labelled %s/%s", tc.path, surface, label)
		}
	}
}
