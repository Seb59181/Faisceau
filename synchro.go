package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Réglages dans un fichier choisi par l'utilisateur, par exemple dans son dossier Google Drive.

const syncName = "Faisceau reglages.json"

var (
	syncMu   sync.Mutex
	pickMu   sync.Mutex
	errOther = errors.New("ce fichier contient autre chose : choisis un autre nom")
)

func driveDirs() []string {
	var out []string
	add := func(d string) {
		if fi, err := os.Stat(d); err == nil && fi.IsDir() {
			out = append(out, d)
		}
	}
	for _, r := range localRoots() {
		add(filepath.Join(r, "Mon Drive"))
		add(filepath.Join(r, "My Drive"))
	}
	if h, err := os.UserHomeDir(); err == nil {
		for _, n := range []string{"Mon Drive", "My Drive", "Google Drive"} {
			add(filepath.Join(h, n))
		}
	}
	return out
}

func syncPlaces() []choice {
	c := []choice{}
	for _, d := range driveDirs() {
		p := filepath.Join(d, syncName) // emplacement d'avant la 3.12
		if _, err := os.Stat(p); err != nil {
			p = filepath.Join(d, "Faisceau", syncName)
		}
		c = append(c, choice{"Google Drive", p})
	}
	for _, v := range []string{"OneDriveConsumer", "OneDrive", "OneDriveCommercial"} {
		if d := os.Getenv(v); d != "" {
			p := filepath.Join(d, syncName)
			seen := false
			for _, x := range c {
				seen = seen || x.Path == p
			}
			if !seen {
				c = append(c, choice{"OneDrive", p})
			}
		}
	}
	return c
}

func isSettings(b []byte) bool {
	var q struct {
		Format string `json:"format"`
	}
	return json.Unmarshal(b, &q) == nil && q.Format == "faisceau-reglages"
}

func setSync(p string) error {
	p = strings.Trim(strings.TrimSpace(p), `"`)
	if p != "" {
		if !filepath.IsAbs(p) {
			return errors.New("indique un chemin complet")
		}
		if !strings.EqualFold(filepath.Ext(p), ".json") {
			p += ".json"
		}
		for _, d := range driveDirs() {
			if filepath.Dir(p) == filepath.Join(d, "Faisceau") {
				os.MkdirAll(filepath.Dir(p), 0o755)
			}
		}
		if fi, err := os.Stat(filepath.Dir(p)); err != nil || !fi.IsDir() {
			return errors.New("ce dossier n'existe pas")
		}
		if b, err := os.ReadFile(p); err == nil && len(b) > 0 && !isSettings(b) {
			return errOther
		}
	}
	c := readConfig()
	c.Sync = p
	writeConfig(c)
	return nil
}

func hashOf(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func readSync(p string) map[string]any {
	if fi, err := os.Stat(filepath.Dir(p)); err != nil || !fi.IsDir() {
		return map[string]any{"err": "dossier absent", "absent": true} // Google Drive n'est pas (encore) lancé
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) || (err == nil && len(b) == 0) {
		return map[string]any{"missing": true, "sha": ""}
	}
	if err != nil {
		return map[string]any{"err": "fichier illisible pour l'instant"}
	}
	if !isSettings(b) {
		return map[string]any{"err": errOther.Error()}
	}
	return map[string]any{"sha": hashOf(b), "data": json.RawMessage(b)}
}

// writeSync refuse d'écrire si le fichier a changé depuis la dernière lecture (autre ordinateur).
func writeSync(p, expect string, b []byte) map[string]any {
	syncMu.Lock()
	defer syncMu.Unlock()
	if p == "" || !isSettings(b) {
		return map[string]any{"err": "réglages invalides"}
	}
	cur := readSync(p)
	if e, ok := cur["err"]; ok {
		return map[string]any{"err": e, "absent": cur["absent"]}
	}
	if cur["sha"] != expect {
		return map[string]any{"conflict": true}
	}
	local := filepath.Dir(configPath())
	if old, err := os.ReadFile(p); err == nil && len(old) > 0 {
		saveFile(filepath.Join(local, "reglages-precedents.json"), old)
	}
	saveFile(filepath.Join(local, "reglages.json"), b) // copie locale si l'écriture échoue
	if err := os.WriteFile(p, b, 0o644); err != nil {
		return map[string]any{"err": "impossible d'écrire dans ce dossier"}
	}
	return map[string]any{"sha": hashOf(b)}
}

func syncRoutes(m *http.ServeMux, api func(int64, func([]byte, *http.Request) any) http.HandlerFunc) {
	state := func(err error) any {
		h, _ := os.Hostname()
		r := map[string]any{"path": readConfig().Sync, "places": syncPlaces(), "pc": h}
		if err != nil {
			r["err"] = err.Error()
		}
		return r
	}
	m.HandleFunc("POST /api/sync", api(1<<16, func(b []byte, _ *http.Request) any {
		var q struct {
			Path *string `json:"path"`
			Open bool    `json:"open"`
		}
		json.Unmarshal(b, &q)
		var err error
		if q.Path != nil {
			err = setSync(*q.Path)
		}
		if p := readConfig().Sync; q.Open && p != "" {
			openDir(filepath.Dir(p))
		}
		return state(err)
	}))
	m.HandleFunc("POST /api/syncpick", api(1<<16, func([]byte, *http.Request) any {
		if !pickMu.TryLock() {
			return state(errors.New("la fenêtre de choix est déjà ouverte"))
		}
		defer pickMu.Unlock()
		dir := filepath.Dir(readConfig().Sync)
		if l := syncPlaces(); readConfig().Sync == "" && len(l) > 0 {
			dir = filepath.Dir(l[0].Path)
		} else if readConfig().Sync == "" {
			dir, _ = os.UserHomeDir()
		}
		p := pickFile(dir, syncName)
		if p == "" {
			return state(nil)
		}
		return state(setSync(p))
	}))
	m.HandleFunc("POST /api/syncread", api(1<<16, func([]byte, *http.Request) any {
		p := readConfig().Sync
		if p == "" {
			return map[string]any{"off": true}
		}
		syncMu.Lock()
		defer syncMu.Unlock()
		return readSync(p)
	}))
	m.HandleFunc("POST /api/syncwrite", api(maxBackup, func(b []byte, r *http.Request) any {
		return writeSync(readConfig().Sync, r.URL.Query().Get("expect"), b)
	}))
}
