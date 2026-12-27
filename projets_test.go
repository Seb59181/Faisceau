package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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
	if r := ask("/api/projget", `{"name":"Faire part été.faisceau"}`); r["data"].(map[string]any)["v"] != 2.0 {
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
	// Google Drive : choix, anciennes versions, modification depuis un autre PC, changement d'endroit
	if r := ask("/api/projsave?place=drive&name=a.faisceau", `{}`); r["err"] == nil {
		t.Fatal("Drive absent : l'enregistrement doit le dire", r)
	}
	os.MkdirAll(filepath.Join(h, "Mon Drive"), 0o755)
	r := ask("/api/projsave?place=drive&name=a.faisceau", `{"apercu":"data:image/png;base64,AAAA","v":1}`)
	if r["ok"] != true {
		t.Fatal(r)
	}
	sha := r["sha"].(string)
	os.WriteFile(filepath.Join(h, "Mon Drive", "Faisceau", "Projets", "a.faisceau"), []byte(`{"v":9}`), 0o644)
	if r := ask("/api/projsave?place=drive&over=1&expect="+sha+"&name=a.faisceau", `{"v":2}`); r["conflict"] != true {
		t.Fatal("version d'un autre PC écrasée", r)
	}
	r = ask("/api/projget", `{"name":"a.faisceau","place":"drive"}`)
	sha = r["sha"].(string)
	for i := 0; i < 13; i++ {
		r = ask("/api/projsave?place=drive&over=1&expect="+sha+"&name=a.faisceau", fmt.Sprintf(`{"apercu":"data:image/png;base64,AAAA","v":%d}`, 100+i))
		if r["ok"] != true {
			t.Fatal(i, r)
		}
		sha = r["sha"].(string)
		time.Sleep(2 * time.Millisecond)
	}
	vs := ask("/api/projvers", `{"name":"a.faisceau","place":"drive"}`)["vers"].([]any)
	if len(vs) != 10 {
		t.Fatal("versions gardées : ", len(vs))
	}
	if r := ask("/api/projget", `{"name":"a.faisceau","place":"drive","ver":"`+vs[0].(map[string]any)["id"].(string)+`"}`); r["data"].(map[string]any)["v"] != 111.0 {
		t.Fatal(r)
	}
	if r := ask("/api/projget", `{"name":"a.faisceau","place":"drive","ver":"../../x"}`); r["err"] == nil {
		t.Fatal("version hors du dossier acceptée")
	}
	fs := ask("/api/projects", `{}`)["files"].([]any)
	if len(fs) != 2 || fs[0].(map[string]any)["place"] != "drive" || fs[0].(map[string]any)["thumb"] != "data:image/png;base64,AAAA" {
		t.Fatal(fs)
	}
	if r := ask("/api/projold", `{"name":"a.faisceau","place":"drive"}`); r["ok"] != true {
		t.Fatal(r)
	}
	if l := ask("/api/projects", `{}`)["files"].([]any); len(l) != 1 {
		t.Fatal(l)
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
