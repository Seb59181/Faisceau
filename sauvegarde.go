package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Sauvegardes .fai quotidiennes sur le disque.

const keepBackups = 30

var (
	backupName = regexp.MustCompile(`^Faisceau \d{4}-\d\d-\d\d\.fai$`)
	maxBackup  = int64(300 << 20)
)

func defaultBackupDir() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, "Faisceau", "Sauvegardes")
}

func backupDir() string {
	if d := readConfig().Backup; d != "" {
		return d
	}
	return defaultBackupDir()
}

type choice struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

func backupChoices() []choice {
	c := []choice{{"Dossier Faisceau", defaultBackupDir()}}
	for _, d := range driveDirs() {
		c = append(c, choice{"Google Drive", filepath.Join(d, "Faisceau")})
	}
	seen := map[string]bool{}
	for _, v := range []string{"OneDriveConsumer", "OneDrive", "OneDriveCommercial"} {
		if d := os.Getenv(v); d != "" && !seen[d] {
			seen[d] = true
			c = append(c, choice{"OneDrive", filepath.Join(d, "Faisceau")})
		}
	}
	if d := backupDir(); func() bool {
		for _, x := range c {
			if x.Path == d {
				return false
			}
		}
		return true
	}() {
		c = append(c, choice{"Dossier choisi", d})
	}
	return c
}

func setBackupDir(d string) error {
	d = strings.Trim(strings.TrimSpace(d), `"`)
	if !filepath.IsAbs(d) {
		return errors.New("Indique un chemin complet, par exemple D:\\Sauvegardes")
	}
	if err := os.MkdirAll(d, 0o755); err != nil {
		return errors.New("Impossible de créer ce dossier")
	}
	t, err := os.CreateTemp(d, ".essai-*")
	if err != nil {
		return errors.New("Faisceau n'a pas le droit d'écrire dans ce dossier")
	}
	t.Close()
	os.Remove(t.Name())
	c := readConfig()
	c.Backup = d
	writeConfig(c)
	return nil
}

func listBackups() (out []map[string]any) {
	out = []map[string]any{}
	es, _ := os.ReadDir(backupDir())
	for _, e := range es {
		if fi, err := e.Info(); err == nil && fi.Mode().IsRegular() && backupName.MatchString(e.Name()) {
			out = append(out, map[string]any{"name": e.Name(), "size": fi.Size()})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i]["name"].(string) > out[j]["name"].(string) })
	return
}

// saveFile écrit d'abord à côté puis remplace : une coupure ne peut pas abîmer la sauvegarde précédente.
func saveFile(p string, b []byte) error {
	if err := os.WriteFile(p+".tmp", b, 0o644); err != nil {
		os.Remove(p + ".tmp")
		return err
	}
	return os.Rename(p+".tmp", p)
}

func backupRoutes(m *http.ServeMux, api func(int64, func([]byte, *http.Request) any) http.HandlerFunc) {
	fail := func(s string) any { return map[string]string{"err": s} }
	m.HandleFunc("POST /api/backup", api(maxBackup, func(b []byte, r *http.Request) any {
		n := r.URL.Query().Get("name")
		if !backupName.MatchString(n) || !json.Valid(b) {
			return fail("sauvegarde invalide")
		}
		d := backupDir()
		if os.MkdirAll(d, 0o755) != nil || saveFile(filepath.Join(d, n), b) != nil {
			return fail("impossible d'écrire dans " + d)
		}
		for i, f := range listBackups() {
			if i >= keepBackups {
				os.Remove(filepath.Join(d, f["name"].(string)))
			}
		}
		return map[string]bool{"ok": true}
	}))
	m.HandleFunc("POST /api/backups", api(1<<16, func(b []byte, _ *http.Request) any {
		var q struct {
			Dir  string `json:"dir"`
			Open bool   `json:"open"`
		}
		json.Unmarshal(b, &q)
		e := ""
		if q.Dir != "" {
			if err := setBackupDir(q.Dir); err != nil {
				e = err.Error()
			}
		}
		if q.Open {
			os.MkdirAll(backupDir(), 0o755)
			openDir(backupDir())
		}
		return map[string]any{"dir": backupDir(), "choices": backupChoices(), "files": listBackups(), "err": e}
	}))
	m.HandleFunc("POST /api/backupget", api(1<<16, func(b []byte, _ *http.Request) any {
		var q struct {
			Name string `json:"name"`
		}
		json.Unmarshal(b, &q)
		if !backupName.MatchString(q.Name) {
			return fail("nom de sauvegarde invalide")
		}
		f, err := os.ReadFile(filepath.Join(backupDir(), q.Name))
		if err != nil || !json.Valid(f) {
			return fail("fichier illisible")
		}
		return json.RawMessage(f)
	}))
}
