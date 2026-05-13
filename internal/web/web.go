package web

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"net"
	"net/http"
	"strings"

	"vibe-running-helper/internal/config"
	"vibe-running-helper/internal/control"
	"vibe-running-helper/internal/inventory"
	"vibe-running-helper/internal/model"
)

type server struct {
	cfg    config.Config
	token  string
	origin string
}

func Run(addr string, cfg config.Config) error {
	token, err := newToken()
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	actual := "http://" + listener.Addr().String()
	s := &server{cfg: cfg, token: token, origin: actual}
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.dashboard)
	mux.HandleFunc("/projects/", s.projectDetail)
	mux.HandleFunc("/api/snapshot", s.apiSnapshot)
	mux.HandleFunc("/api/stop/plan", s.apiStopPlan)
	mux.HandleFunc("/api/stop/execute", s.apiStopExecute)
	fmt.Printf("listening on %s\n", actual)
	fmt.Printf("token: %s\n", token)
	return http.Serve(listener, mux)
}

func (s *server) dashboard(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	snap, err := inventory.Snapshot(s.cfg)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeHTML(w, "Projects", func() string {
		var b strings.Builder
		b.WriteString("<h1>Projects</h1>")
		b.WriteString("<table><thead><tr><th>Project</th><th>Workspace</th><th>Services</th><th>OpenSpec</th><th>Metadata</th></tr></thead><tbody>")
		for _, p := range snap.Projects {
			openSpec := "unavailable"
			if p.OpenSpec.Available {
				openSpec = fmt.Sprintf("%d changes, %d specs", len(p.OpenSpec.ActiveChanges), len(p.OpenSpec.Specs))
			}
			b.WriteString("<tr>")
			b.WriteString("<td><a href=\"/projects/" + html.EscapeString(p.ID) + "\">" + html.EscapeString(p.Name) + "</a></td>")
			b.WriteString("<td>" + html.EscapeString(p.WorkspaceGroup) + "</td>")
			b.WriteString(fmt.Sprintf("<td>%d</td>", len(p.RuntimeServices)))
			b.WriteString("<td>" + html.EscapeString(openSpec) + "</td>")
			b.WriteString("<td>" + html.EscapeString(strings.Join(p.MetadataSources, ", ")) + "</td>")
			b.WriteString("</tr>")
		}
		b.WriteString("</tbody></table>")
		return b.String()
	})
}

func (s *server) projectDetail(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/projects/")
	if id == "" {
		http.NotFound(w, r)
		return
	}
	snap, err := inventory.Snapshot(s.cfg)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var project *model.ProjectRecord
	for i := range snap.Projects {
		if snap.Projects[i].ID == id {
			project = &snap.Projects[i]
			break
		}
	}
	if project == nil {
		http.NotFound(w, r)
		return
	}
	writeHTML(w, project.Name, func() string {
		var b strings.Builder
		b.WriteString("<p><a href=\"/\">Projects</a></p>")
		b.WriteString("<h1>" + html.EscapeString(project.Name) + "</h1>")
		b.WriteString("<p><code>" + html.EscapeString(project.Root) + "</code></p>")
		b.WriteString("<h2>Run</h2><table><thead><tr><th>#</th><th>Service</th><th>Port</th><th>State</th><th>Stop</th></tr></thead><tbody>")
		for _, svc := range snap.Services {
			if svc.Project == nil || svc.Project.ID != project.ID {
				continue
			}
			b.WriteString("<tr>")
			b.WriteString(fmt.Sprintf("<td>%d</td>", svc.Index))
			b.WriteString("<td>" + html.EscapeString(svc.Identity) + "</td>")
			b.WriteString(fmt.Sprintf("<td>%d</td>", svc.PrimaryPort))
			b.WriteString("<td>" + html.EscapeString(string(svc.Classification)) + "</td>")
			b.WriteString("<td><code>POST /api/stop/plan</code></td>")
			b.WriteString("</tr>")
		}
		b.WriteString("</tbody></table>")
		b.WriteString("<h2>OpenSpec</h2>")
		if project.OpenSpec.Available {
			b.WriteString("<p>Active changes: " + html.EscapeString(strings.Join(project.OpenSpec.ActiveChanges, ", ")) + "</p>")
			b.WriteString("<p>Specs: " + html.EscapeString(strings.Join(project.OpenSpec.Specs, ", ")) + "</p>")
		} else {
			b.WriteString("<p>Unavailable</p>")
		}
		b.WriteString("<h2>Metadata</h2><p>" + html.EscapeString(strings.Join(project.MetadataSources, ", ")) + "</p>")
		return b.String()
	})
}

func (s *server) apiSnapshot(w http.ResponseWriter, r *http.Request) {
	snap, err := inventory.Snapshot(s.cfg)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, snap)
}

func (s *server) apiStopPlan(w http.ResponseWriter, r *http.Request) {
	if !s.allowDestructive(w, r) {
		return
	}
	var req stopRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	snap, err := inventory.Snapshot(s.cfg)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, control.CreatePlan(snap, req.Selector()))
}

func (s *server) apiStopExecute(w http.ResponseWriter, r *http.Request) {
	if !s.allowDestructive(w, r) {
		return
	}
	var plan model.StopPlan
	if err := json.NewDecoder(r.Body).Decode(&plan); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	result, err := control.Execute(plan, s.cfg)
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	writeJSON(w, result)
}

func (s *server) allowDestructive(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return false
	}
	if r.Header.Get("X-VRH-Token") != s.token {
		http.Error(w, "missing or invalid token", http.StatusUnauthorized)
		return false
	}
	origin := r.Header.Get("Origin")
	if origin != "" && origin != s.origin {
		http.Error(w, "origin rejected", http.StatusForbidden)
		return false
	}
	return true
}

type stopRequest struct {
	ServiceID string `json:"serviceId"`
	Index     int    `json:"index"`
	Port      int    `json:"port"`
	Project   string `json:"project"`
	AllDev    bool   `json:"allDev"`
	Force     bool   `json:"force"`
}

func (r stopRequest) Selector() model.StopSelector {
	return model.StopSelector{
		ServiceID: r.ServiceID,
		Index:     r.Index,
		Port:      r.Port,
		Project:   r.Project,
		AllDev:    r.AllDev,
		Force:     r.Force,
	}
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(value)
}

func writeHTML(w http.ResponseWriter, title string, body func() string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, "<!doctype html><html><head><meta charset=\"utf-8\"><title>%s</title><style>%s</style></head><body>%s</body></html>",
		html.EscapeString(title),
		"body{font-family:-apple-system,BlinkMacSystemFont,Segoe UI,sans-serif;margin:32px;line-height:1.4}table{border-collapse:collapse;width:100%}th,td{border-bottom:1px solid #ddd;padding:8px;text-align:left}code{background:#f5f5f5;padding:2px 4px;border-radius:4px}",
		body(),
	)
}

func newToken() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
