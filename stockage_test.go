package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStockage(t *testing.T) {
	h := t.TempDir()
	for _, v := range []string{"HOME", "USERPROFILE"} {
		t.Setenv(v, h)
	}
	for _, v := range []string{"XDG_CACHE_HOME", "LOCALAPPDATA", "APPDATA"} {
		t.Setenv(v, filepath.Join(h, "cache"))
	}
	for _, v := range []string{"OneDrive", "OneDriveConsumer", "OneDriveCommercial"} {
		t.Setenv(v, "")
	}
	m := http.NewServeMux()
	api := func(_ int64, f func([]byte, *http.Request) any) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			json.NewEncoder(w).Encode(f(b, r))
		}
	}
	projectRoutes(m, api)
	syncRoutes(m, api)
	storageRoutes(m, api)
	ask := func(u, b string) map[string]any {
		w := httptest.NewRecorder()
		m.ServeHTTP(w, httptest.NewRequest("POST", u, strings.NewReader(b)))
		var o map[string]any
		json.Unmarshal(w.Body.Bytes(), &o)
		return o
	}
	js := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	mega := filepath.Join(h, "MEGA")
	os.MkdirAll(mega, 0o755)
	has := func(p ...string) bool {
		_, err := os.Stat(filepath.Join(append([]string{mega, "FAISCEAU"}, p...)...))
		return err == nil
	}
	ask("/api/projsave?name=a.faisceau", `{"v":1}`)
	ask("/api/projsave?name=a.faisceau&over=1", `{"v":2}`)
	font := "\x00\x01\x00\x00police"
	if r := ask("/api/fontsave?name="+url.QueryEscape("Ma police.ttf"), font); r["ok"] != true {
		t.Fatal(r)
	}
	for _, n := range []string{"../x.ttf", "x.exe", ".ttf"} {
		if r := ask("/api/fontsave?name="+url.QueryEscape(n), font); r["err"] == nil {
			t.Fatal("police acceptée : ", n)
		}
	}
	if r := ask("/api/fontsave?name=x.ttf", "MZ pas une police"); r["err"] == nil {
		t.Fatal("contenu accepté")
	}
	r := ask("/api/store", `{}`)
	if p := r["places"].([]any); len(p) != 1 || p[0].(map[string]any)["name"] != "MEGA" || p[0].(map[string]any)["used"] != false {
		t.Fatal(r)
	}
	if r = ask("/api/store", js(map[string]any{"what": "maq", "base": mega, "copy": true})); r["err"] != nil || r["copied"] != 1.0 || r["storeName"] != "MEGA" {
		t.Fatal(r)
	}
	if !has("MAQUETTES", "a.faisceau") || !has("MAQUETTES", "Anciennes versions", "a") {
		t.Fatal("dessins non copiés")
	}
	if _, err := os.Stat(filepath.Join(projectDir(), "a.faisceau")); err != nil {
		t.Fatal("l'original doit rester")
	}
	if r = ask("/api/store", js(map[string]any{"what": "par", "base": mega})); r["err"] != nil || r["syncName"] != "MEGA" {
		t.Fatal(r)
	}
	if !has("PARAMETRES", "Polices", "Ma police.ttf") {
		t.Fatal("polices non copiées")
	}
	if r = ask("/api/syncwrite?expect=", `{"format":"faisceau-reglages","donnees":{}}`); r["sha"] == nil {
		t.Fatal(r)
	}
	if p := ask("/api/store", `{}`)["places"].([]any); p[0].(map[string]any)["used"] != true {
		t.Fatal("dossier existant non reconnu")
	}
	// nouvelle machine : on désigne directement le dossier FAISCEAU
	os.Remove(configPath())
	if r = ask("/api/store", js(map[string]any{"what": "maq", "base": filepath.Join(mega, "FAISCEAU")})); r["store"] != filepath.Join(mega, "FAISCEAU") {
		t.Fatal(r)
	}
	if has("FAISCEAU") {
		t.Fatal("dossier imbriqué")
	}
	if l := ask("/api/projects", `{}`)["files"].([]any); len(l) != 2 {
		t.Fatal(l)
	}
	// service débranché : rien n'est recréé
	os.Rename(mega, mega+"-off")
	if r = ask("/api/store", `{}`); r["ok"] != false {
		t.Fatal(r)
	}
	if r = ask("/api/projsave?place=drive&name=b.faisceau", `{}`); r["err"] == nil || isDir(mega) {
		t.Fatal(r)
	}
	if r = ask("/api/store", `{"what":"maq","base":""}`); r["store"] != "" {
		t.Fatal(r)
	}
}
