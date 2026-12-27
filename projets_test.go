package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestProjets(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	m := http.NewServeMux()
	projectRoutes(m, func(_ int64, f func([]byte, *http.Request) any) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			b := make([]byte, r.ContentLength)
			r.Body.Read(b)
			json.NewEncoder(w).Encode(f(b, r))
		}
	})
	ask := func(u, b string) map[string]any {
		w := httptest.NewRecorder()
		m.ServeHTTP(w, httptest.NewRequest("POST", u, strings.NewReader(b)))
		var o map[string]any
		json.Unmarshal(w.Body.Bytes(), &o)
		return o
	}
	if r := ask("/api/projsave?name=Faire+part+%C3%A9t%C3%A9.faisceau", `{"v":1}`); r["ok"] != true {
		t.Fatal(r)
	}
	if r := ask("/api/projsave?name=Faire+part+%C3%A9t%C3%A9.faisceau", `{"v":2}`); r["exists"] != true {
		t.Fatal("un projet existant ne doit pas être écrasé sans accord", r)
	}
	if r := ask("/api/projsave?over=1&name=Faire+part+%C3%A9t%C3%A9.faisceau", `{"v":2}`); r["ok"] != true {
		t.Fatal(r)
	}
	if r := ask("/api/projget", `{"name":"Faire part été.faisceau"}`); r["v"] != 2.0 {
		t.Fatal(r)
	}
	for _, n := range []string{"..%2Fx.faisceau", "x.exe", "a%5Cb.faisceau", "CON.faisceau", ".faisceau", "x%20.faisceau"} {
		if r := ask("/api/projsave?name="+n, `{}`); r["err"] == nil {
			t.Fatal("nom accepté : ", n)
		}
	}
	if l := ask("/api/projects", `{}`)["files"].([]any); len(l) != 1 {
		t.Fatal(l)
	}
	if _, err := os.Stat(projectDir()); err != nil {
		t.Fatal(err)
	}
	n := 0
	closeNow = func() { n++ }
	defer func() { closeNow = func() {}; closeOK.Store(false) }()
	ask("/api/close", `{"step":"ack"}`)
	if n != 0 || !closeAck.Load() || closeOK.Load() {
		t.Fatal("fermeture trop tôt")
	}
	ask("/api/close", `{"step":"quit"}`)
	if n != 1 || !closeOK.Load() {
		t.Fatal("fermeture ignorée")
	}
}
