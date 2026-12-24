//go:build essai

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReglagesPartages(t *testing.T) {
	d := t.TempDir()
	t.Setenv("LOCALAPPDATA", filepath.Join(d, "local"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(d, "local"))
	os.MkdirAll(filepath.Dir(configPath()), 0o755)
	p := filepath.Join(d, "reglages.json")
	a, b := []byte(`{"format":"faisceau-reglages","n":1}`), []byte(`{"format":"faisceau-reglages","n":2}`)
	if err := setSync(p); err != nil {
		t.Fatal(err)
	}
	if readSync(p)["missing"] != true {
		t.Fatal("fichier absent mal reconnu")
	}
	r := writeSync(p, "", a)
	s, _ := r["sha"].(string)
	if s == "" || readSync(p)["sha"] != s {
		t.Fatal("écriture", r)
	}
	os.WriteFile(p, b, 0o644) // un autre ordinateur
	if writeSync(p, s, a)["conflict"] != true {
		t.Fatal("la version de l'autre ordinateur aurait été écrasée")
	}
	if readSync(filepath.Join(d, "absent", "x.json"))["absent"] != true {
		t.Fatal("dossier absent mal reconnu")
	}
	o := filepath.Join(d, "autre.json")
	os.WriteFile(o, []byte(`{"a":1}`), 0o644)
	if setSync(o) == nil || readConfig().Sync != p {
		t.Fatal("un fichier étranger ne doit pas être choisi")
	}
}
