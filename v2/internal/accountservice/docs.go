package accountservice

import (
	_ "embed"
	"encoding/json"
	"html/template"
	"net/http"
	"strings"
)

// The JSON specification is the source for both the downloadable OpenAPI
// document and the HTML reference. No CDN or browser scripts are required.
//
//go:embed apidocs/openapi.json
var apiSpecification []byte

//go:embed apidocs/index.html
var apiDocsHTML string

var apiDocsTemplate = template.Must(template.New("api-docs").Funcs(template.FuncMap{
	"upper": strings.ToUpper,
	"json": func(v any) (string, error) {
		b, err := json.MarshalIndent(v, "", "  ")
		return string(b), err
	},
}).Parse(apiDocsHTML))

func (s *Server) apiDocs(w http.ResponseWriter, r *http.Request) {
	var spec map[string]any
	if err := json.Unmarshal(apiSpecification, &spec); err != nil {
		http.Error(w, "API documentation unavailable", http.StatusInternalServerError)
		return
	}
	servers := make([]map[string]string, 0, len(s.Config.Consumers))
	for _, c := range s.Config.Consumers {
		// Consumers also contain OAuth client secrets. Project only public fields.
		servers = append(servers, map[string]string{"url": strings.TrimRight(c.APIURL, "/"), "description": c.Name})
	}
	spec["servers"] = servers
	if r.URL.Path == "/docs/openapi.json" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(spec)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	apiDocsTemplate.Execute(w, spec)
}
