//go:build essai

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestPriseDirecte(t *testing.T) {
	d := t.TempDir()
	t.Setenv("LOCALAPPDATA", d)
	t.Setenv("XDG_CACHE_HOME", d)
	os.MkdirAll(filepath.Dir(configPath()), 0o755)
	var on, stuck atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret-essai" {
			w.WriteHeader(401)
			return
		}
		st := map[bool]string{true: "on", false: "off"}
		switch r.URL.Path {
		case "/api/services/homeassistant/turn_on", "/api/services/homeassistant/turn_off":
			var q map[string]string
			json.NewDecoder(r.Body).Decode(&q)
			if !stuck.Load() && q["entity_id"] == "switch.air" { // les autres noms n'agissent pas sur la prise
				v := strings.HasSuffix(r.URL.Path, "on")
				time.AfterFunc(300*time.Millisecond, func() { on.Store(v) })
			}
			w.Write([]byte("[]"))
		case "/api/states/switch.air":
			json.NewEncoder(w).Encode(map[string]any{"entity_id": "switch.air", "state": st[on.Load()]})
		case "/api/states":
			w.Write([]byte(`[{"entity_id":"switch.air","state":"off","attributes":{"friendly_name":"Air"}},{"entity_id":"sensor.x","state":"1"}]`))
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	if haSet(srv.URL, "") == nil {
		t.Fatal("connexion sans jeton acceptée")
	}
	if err := haSet(srv.URL+"/", "secret-essai"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(configPath())
	if strings.Contains(string(b), "secret-essai") {
		t.Fatal("jeton lisible dans le fichier")
	}
	if haSet("http://ailleurs:8123", "") == nil {
		t.Fatal("jeton réutilisé pour une autre adresse")
	}
	if l, err := haPlugs(); err != nil || len(l) != 1 || l[0]["name"] != "Air" {
		t.Fatal("liste", l, err)
	}
	if err := plugSet("switch.air", true); err != nil || !on.Load() {
		t.Fatal("allumage non confirmé", err)
	}
	if plugSet("switch.absente", true) == nil || plugSet("lock.porte", true) == nil {
		t.Fatal("prise inconnue acceptée")
	}
	plugOn = "switch.air"
	plugOff()
	if on.Load() || plugOn != "" {
		t.Fatal("la prise reste allumée à la fermeture")
	}
	stuck.Store(true)
	if plugSet("switch.air", true) == nil {
		t.Fatal("une prise bloquée passe pour allumée")
	}
	plugOn = ""
}
