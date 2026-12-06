package accountservice

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

func parseHTMLDoc(t *testing.T, raw string) *html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("parse HTML: %v", err)
	}
	return doc
}

func htmlAttr(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val, true
		}
	}
	return "", false
}

func htmlHasClass(n *html.Node, class string) bool {
	val, ok := htmlAttr(n, "class")
	if !ok {
		return false
	}
	return slices.Contains(strings.Fields(val), class)
}

func htmlText(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(cur *html.Node) {
		if cur.Type == html.TextNode {
			b.WriteString(cur.Data)
		}
		for c := cur.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

func findHTMLNodes(root *html.Node, match func(*html.Node) bool) []*html.Node {
	var out []*html.Node
	var walk func(*html.Node)
	walk = func(cur *html.Node) {
		if match(cur) {
			out = append(out, cur)
		}
		for c := cur.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(root)
	return out
}

func TestPublicAPIDocsProjectOnlyPublicEnvironmentFields(t *testing.T) {
	s, ts := testService(t)
	for _, path := range []string{"/docs/", "/docs/openapi.json"} {
		resp, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("%s: status=%d error=%v", path, resp.StatusCode, err)
		}
		for _, c := range s.Config.Consumers {
			if strings.Contains(string(b), c.Secret) || strings.Contains(string(b), c.RedirectURI) {
				t.Fatal("private OAuth consumer fields exposed in docs")
			}
			if !strings.Contains(string(b), c.APIURL) {
				t.Fatal("environment base URL missing from docs")
			}
		}
		if path == "/docs/" {
			doc := parseHTMLDoc(t, string(b))
			if !strings.Contains(htmlText(doc), "EquipItem") {
				t.Fatal("HTML reference did not render EquipItem documentation")
			}
			continue
		}
		var spec struct {
			OpenAPI string `json:"openapi"`
			Paths   map[string]map[string]struct {
				Security []map[string][]string `json:"security"`
			} `json:"paths"`
		}
		if err := json.Unmarshal(b, &spec); err != nil || spec.OpenAPI != "3.0.3" {
			t.Fatalf("invalid OpenAPI document: %v", err)
		}
		for path, methods := range spec.Paths {
			for method, op := range methods {
				protected := method == "post" || strings.Contains(path, "/GetMembershipsForCurrentUser/") || strings.HasPrefix(path, "/Sandbox/") || strings.Contains(path, "/MyAccount/")
				if protected != (len(op.Security) != 0) {
					t.Errorf("incorrect documented authentication for %s %s", method, path)
				}
			}
		}
	}
}
