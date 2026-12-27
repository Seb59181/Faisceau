package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync/atomic"
)

// Projets enregistrés par Faisceau, dans Faisceau\Projets, et fermeture décidée par la page.

const projExt = ".faisceau"

var (
	badName  = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)
	reserved = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com\d|lpt\d)(\..*)?$`)
	closeAck atomic.Bool // la page a reçu la demande de fermeture
	closeOK  atomic.Bool // la page a donné son accord
	closeNow = func() {} // relance la fermeture de la fenêtre
)

func projectDir() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, "Faisceau", "Projets")
}

func projectName(n string) (string, bool) {
	b := strings.TrimSuffix(n, projExt)
	ok := n == b+projExt && b != "" && len([]rune(b)) <= 120 && !badName.MatchString(b) && !reserved.MatchString(b) &&
		strings.TrimSpace(b) == b && !strings.HasPrefix(b, ".") && !strings.HasSuffix(b, ".")
	return n, ok
}

func listProjects() []map[string]any {
	out := []map[string]any{}
	es, _ := os.ReadDir(projectDir())
	for _, e := range es {
		if _, ok := projectName(e.Name()); !ok {
			continue
		}
		if fi, err := e.Info(); err == nil && fi.Mode().IsRegular() {
			out = append(out, map[string]any{"name": e.Name(), "t": fi.ModTime().UnixMilli(), "size": fi.Size()})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i]["t"].(int64) > out[j]["t"].(int64) })
	return out
}

func projectRoutes(m *http.ServeMux, api func(int64, func([]byte, *http.Request) any) http.HandlerFunc) {
	fail := func(s string) any { return map[string]any{"err": s} }
	m.HandleFunc("POST /api/projects", api(1<<16, func(b []byte, _ *http.Request) any {
		var q struct {
			Open bool `json:"open"`
		}
		json.Unmarshal(b, &q)
		if q.Open {
			os.MkdirAll(projectDir(), 0o755)
			openDir(projectDir())
		}
		return map[string]any{"dir": projectDir(), "files": listProjects()}
	}))
	m.HandleFunc("POST /api/projsave", api(maxBackup, func(b []byte, r *http.Request) any {
		n, ok := projectName(r.URL.Query().Get("name"))
		if !ok || !json.Valid(b) {
			return fail("nom de projet refusé")
		}
		p := filepath.Join(projectDir(), n)
		if _, err := os.Stat(p); err == nil && r.URL.Query().Get("over") != "1" {
			return map[string]any{"exists": true}
		}
		if os.MkdirAll(projectDir(), 0o755) != nil || saveFile(p, b) != nil {
			return fail("impossible d'écrire dans " + projectDir())
		}
		return map[string]any{"ok": true, "name": n, "dir": projectDir()}
	}))
	m.HandleFunc("POST /api/projget", api(1<<16, func(b []byte, _ *http.Request) any {
		var q struct {
			Name string `json:"name"`
		}
		json.Unmarshal(b, &q)
		n, ok := projectName(q.Name)
		if !ok {
			return fail("nom de projet refusé")
		}
		f, err := os.ReadFile(filepath.Join(projectDir(), n))
		if err != nil || !json.Valid(f) {
			return fail("fichier illisible")
		}
		return json.RawMessage(f)
	}))
	m.HandleFunc("POST /api/close", api(1<<16, func(b []byte, _ *http.Request) any {
		var q struct {
			Step string `json:"step"`
		}
		json.Unmarshal(b, &q)
		closeAck.Store(true)
		if q.Step == "quit" {
			closeOK.Store(true)
			closeNow()
		}
		return map[string]bool{"ok": true}
	}))
}
