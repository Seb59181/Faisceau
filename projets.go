package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Projets enregistrés par Faisceau, dans Faisceau\Projets, et fermeture décidée par la page.

const projExt = ".faisceau"

var (
	badName  = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)
	reserved = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com\d|lpt\d)(\..*)?$`)
	projMu   sync.Mutex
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

// placeDir : dossier des projets, sur le PC ou dans Google Drive (vide si Drive n'est pas là).
func placeDir(place string) string {
	if place != "drive" {
		return projectDir()
	}
	if h := readConfig().Store; h != "" { // stockage choisi (3.15) ; vide s'il est débranché
		if !isDir(filepath.Dir(h)) {
			return ""
		}
		return filepath.Join(h, maqName)
	}
	for _, d := range driveDirs() {
		return filepath.Join(d, "Faisceau", "Projets")
	}
	return ""
}

const (
	oldDir  = "Anciennes versions"
	keepOld = 10
)

var thumbRe = regexp.MustCompile(`^\{"apercu":"(data:image/[a-z]+;base64,[A-Za-z0-9+/=]*)"`)

func thumbOf(p string) string { // l'aperçu est au tout début du fichier
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	b := make([]byte, 64<<10)
	n, _ := io.ReadFull(f, b)
	if m := thumbRe.FindSubmatch(b[:n]); m != nil {
		return string(m[1])
	}
	return ""
}

func listProjects() []map[string]any {
	out := []map[string]any{}
	for _, pl := range []string{"", "drive"} {
		d := placeDir(pl)
		if d == "" {
			continue
		}
		es, _ := os.ReadDir(d)
		for _, e := range es {
			if _, ok := projectName(e.Name()); !ok {
				continue
			}
			if fi, err := e.Info(); err == nil && fi.Mode().IsRegular() {
				out = append(out, map[string]any{"name": e.Name(), "t": fi.ModTime().UnixMilli(), "size": fi.Size(), "place": pl})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i]["t"].(int64) > out[j]["t"].(int64) })
	for i, f := range out {
		if i < 24 {
			f["thumb"] = thumbOf(filepath.Join(placeDir(f["place"].(string)), f["name"].(string)))
		}
	}
	return out
}

func versionDir(dir, name string) string {
	return filepath.Join(dir, oldDir, strings.TrimSuffix(name, projExt))
}

var versionID = regexp.MustCompile(`^\d{13}$`)

func listVersions(dir, name string) []map[string]any {
	out := []map[string]any{}
	es, _ := os.ReadDir(versionDir(dir, name))
	for i := len(es) - 1; i >= 0; i-- {
		id := strings.TrimSuffix(es[i].Name(), projExt)
		if t, err := strconv.ParseInt(id, 10, 64); err == nil && versionID.MatchString(id) {
			out = append(out, map[string]any{"id": id, "t": t})
		}
	}
	return out
}

// keepVersion range une copie de l'ancien contenu et ne garde que les dernières.
func keepVersion(dir, name string, b []byte) error {
	d := versionDir(dir, name)
	if err := os.MkdirAll(d, 0o755); err != nil {
		return err
	}
	if err := saveFile(filepath.Join(d, fmt.Sprintf("%013d%s", time.Now().UnixMilli(), projExt)), b); err != nil {
		return err
	}
	for i, v := range listVersions(dir, name) {
		if i >= keepOld {
			os.Remove(filepath.Join(d, v["id"].(string)+projExt))
		}
	}
	return nil
}

func projectRoutes(m *http.ServeMux, api func(int64, func([]byte, *http.Request) any) http.HandlerFunc) {
	fail := func(s string) any { return map[string]any{"err": s} }
	type ask struct {
		Name  string `json:"name"`
		Place string `json:"place"`
		Ver   string `json:"ver"`
		Open  bool   `json:"open"`
	}
	const noDrive = "le dossier de stockage n'est pas disponible sur ce PC"
	find := func(b []byte) (q ask, dir string, err any) {
		json.Unmarshal(b, &q)
		if dir = placeDir(q.Place); dir == "" {
			return q, "", fail(noDrive)
		}
		if _, ok := projectName(q.Name); !ok {
			return q, "", fail("nom de projet refusé")
		}
		return q, dir, nil
	}
	m.HandleFunc("POST /api/projects", api(1<<16, func(b []byte, _ *http.Request) any {
		var q ask
		json.Unmarshal(b, &q)
		if d := placeDir(q.Place); q.Open && d != "" {
			os.MkdirAll(d, 0o755)
			openDir(d)
		}
		name := "Google Drive"
		if h := readConfig().Store; h != "" {
			name = storageName(h)
		}
		return map[string]any{"dir": projectDir(), "drive": placeDir("drive"), "driveName": name, "files": listProjects()}
	}))
	m.HandleFunc("POST /api/projsave", api(maxBackup, func(b []byte, r *http.Request) any {
		v := r.URL.Query()
		dir := placeDir(v.Get("place"))
		if dir == "" {
			return fail(noDrive)
		}
		n, ok := projectName(v.Get("name"))
		if !ok || !json.Valid(b) {
			return fail("nom de projet refusé")
		}
		projMu.Lock()
		defer projMu.Unlock()
		p := filepath.Join(dir, n)
		if old, err := os.ReadFile(p); err == nil {
			if v.Get("over") != "1" {
				return map[string]any{"exists": true}
			}
			if x := v.Get("expect"); x != "" && x != hashOf(old) { // enregistré entre-temps depuis un autre PC
				return map[string]any{"conflict": true}
			}
			if hashOf(old) != hashOf(b) && keepVersion(dir, n, old) != nil {
				return fail("impossible de garder l'ancienne version")
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return fail("fichier illisible pour l'instant")
		}
		if os.MkdirAll(dir, 0o755) != nil || saveFile(p, b) != nil {
			return fail("impossible d'écrire dans " + dir)
		}
		return map[string]any{"ok": true, "name": n, "dir": dir, "sha": hashOf(b)}
	}))
	m.HandleFunc("POST /api/projget", api(1<<16, func(b []byte, _ *http.Request) any {
		q, dir, bad := find(b)
		if bad != nil {
			return bad
		}
		p := filepath.Join(dir, q.Name)
		if q.Ver != "" {
			if !versionID.MatchString(q.Ver) {
				return fail("version inconnue")
			}
			p = filepath.Join(versionDir(dir, q.Name), q.Ver+projExt)
		}
		f, err := os.ReadFile(p)
		if err != nil || !json.Valid(f) {
			return fail("fichier illisible")
		}
		return map[string]any{"data": json.RawMessage(f), "sha": hashOf(f)}
	}))
	m.HandleFunc("POST /api/projvers", api(1<<16, func(b []byte, _ *http.Request) any {
		q, dir, bad := find(b)
		if bad != nil {
			return bad
		}
		return map[string]any{"vers": listVersions(dir, q.Name)}
	}))
	// projold : le dessin a changé d'endroit, l'exemplaire d'origine est rangé dans les anciennes versions
	m.HandleFunc("POST /api/projold", api(1<<16, func(b []byte, _ *http.Request) any {
		q, dir, bad := find(b)
		if bad != nil {
			return bad
		}
		projMu.Lock()
		defer projMu.Unlock()
		p := filepath.Join(dir, q.Name)
		f, err := os.ReadFile(p)
		if err != nil || keepVersion(dir, q.Name, f) != nil || os.Remove(p) != nil {
			return fail("exemplaire d'origine non déplacé")
		}
		return map[string]any{"ok": true}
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
