package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Stockage au choix : Faisceau crée FAISCEAU\PARAMETRES et FAISCEAU\MAQUETTES dans le dossier désigné.
// C'est l'application du service (MEGA, Google Drive…) qui envoie ensuite les fichiers en ligne.

const (
	homeName = "FAISCEAU"
	parName  = "PARAMETRES"
	maqName  = "MAQUETTES"
	fontName = "Polices"
)

type storage struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Root string `json:"root"`
	Used bool   `json:"used"` // un dossier FAISCEAU avec des paramètres s'y trouve déjà
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

func storages() []storage {
	out, seen := []storage{}, map[string]bool{}
	add := func(id, name, root string) {
		k := strings.ToLower(filepath.Clean(root))
		if root == "" || !filepath.IsAbs(root) || seen[k] || !isDir(root) {
			return
		}
		seen[k] = true
		_, err := os.Stat(filepath.Join(homeOf(root), parName, syncName))
		out = append(out, storage{id, name, root, err == nil})
	}
	h, _ := os.UserHomeDir()
	bases := append([]string{h, filepath.Join(h, "Documents")}, localRoots()...)
	for _, b := range bases {
		for _, n := range []string{"MEGA", "MEGAsync"} {
			add("mega", "MEGA", filepath.Join(b, n))
		}
	}
	for _, d := range driveDirs() {
		add("google", "Google Drive", d)
	}
	for _, v := range []string{"OneDriveConsumer", "OneDrive", "OneDriveCommercial"} {
		add("onedrive", "OneDrive", os.Getenv(v))
	}
	for _, v := range []string{"LOCALAPPDATA", "APPDATA"} {
		b, err := os.ReadFile(filepath.Join(os.Getenv(v), "Dropbox", "info.json"))
		var q map[string]struct {
			Path string `json:"path"`
		}
		if err == nil && json.Unmarshal(b, &q) == nil {
			for _, x := range q {
				add("dropbox", "Dropbox", x.Path)
			}
		}
	}
	for _, b := range bases {
		add("dropbox", "Dropbox", filepath.Join(b, "Dropbox"))
	}
	return out
}

// homeOf : le dossier FAISCEAU lui-même, ou celui à créer dans le dossier désigné.
func homeOf(base string) string {
	if strings.EqualFold(filepath.Base(base), homeName) || isDir(filepath.Join(base, parName)) || isDir(filepath.Join(base, maqName)) {
		return base
	}
	return filepath.Join(base, homeName)
}

func under(p, root string) bool {
	r, err := filepath.Rel(root, p)
	return err == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator))
}

func storageName(p string) string {
	for _, s := range storages() {
		if under(p, s.Root) {
			return s.Name
		}
	}
	return "Dossier choisi"
}

// copyMissing recopie un dossier sans jamais remplacer ni effacer.
func copyMissing(from, to, ext string) (n int, err error) {
	if !isDir(from) || strings.EqualFold(filepath.Clean(from), filepath.Clean(to)) {
		return 0, nil
	}
	err = filepath.WalkDir(from, func(p string, d fs.DirEntry, e error) error {
		if e != nil || !d.Type().IsRegular() || ext != "" && !strings.EqualFold(filepath.Ext(p), ext) {
			return e
		}
		r, _ := filepath.Rel(from, p)
		dst := filepath.Join(to, r)
		if _, e := os.Stat(dst); e == nil {
			return nil
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		if e = os.MkdirAll(filepath.Dir(dst), 0o755); e != nil {
			return e
		}
		if e = saveFile(dst, b); e != nil {
			return e
		}
		if fi, e := d.Info(); e == nil {
			os.Chtimes(dst, fi.ModTime(), fi.ModTime())
		}
		if filepath.Dir(r) == "." {
			n++
		}
		return nil
	})
	return n, err
}

func fontDir() string {
	if p := readConfig().Sync; p != "" && strings.EqualFold(filepath.Base(filepath.Dir(p)), parName) && isDir(filepath.Dir(p)) {
		return filepath.Join(filepath.Dir(p), fontName)
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, "Faisceau", fontName)
}

func fontOK(name string, b []byte) bool {
	e := strings.ToLower(filepath.Ext(name))
	if e != ".ttf" && e != ".otf" && e != ".woff" && e != ".woff2" {
		return false
	}
	s := strings.TrimSuffix(name, filepath.Ext(name))
	if s == "" || len([]rune(s)) > 100 || badName.MatchString(s) || reserved.MatchString(s) || strings.HasPrefix(s, ".") || strings.TrimSpace(s) != s {
		return false
	}
	if b == nil {
		return true
	}
	for _, m := range []string{"\x00\x01\x00\x00", "OTTO", "true", "wOFF", "wOF2"} {
		if bytes.HasPrefix(b, []byte(m)) {
			return true
		}
	}
	return false
}

func setStorage(what, base string, copyOld bool) (n int, err error) {
	base = strings.Trim(strings.TrimSpace(base), `"`)
	if base == "" {
		if what == "par" {
			old := fontDir()
			if err = setSync(""); err == nil {
				copyMissing(old, fontDir(), "")
			}
			return 0, err
		}
		c := readConfig()
		c.Store = ""
		writeConfig(c)
		return 0, nil
	}
	if !filepath.IsAbs(base) || !isDir(base) {
		return 0, errors.New("ce dossier n'existe pas")
	}
	h := homeOf(base)
	no := errors.New("impossible d'écrire dans ce dossier")
	if what == "par" {
		d, old := filepath.Join(h, parName), fontDir()
		if os.MkdirAll(d, 0o755) != nil {
			return 0, no
		}
		if err = setSync(filepath.Join(d, syncName)); err != nil {
			return 0, err
		}
		copyMissing(old, fontDir(), "")
		return 0, nil
	}
	d, before := filepath.Join(h, maqName), placeDir("drive")
	if os.MkdirAll(d, 0o755) != nil {
		return 0, no
	}
	if copyOld {
		for _, f := range []string{projectDir(), before} {
			if f == "" {
				continue
			}
			k, e := copyMissing(f, d, projExt)
			n += k
			if e != nil {
				return n, errors.New("la copie des dessins s'est arrêtée : vérifie la place disponible")
			}
		}
	}
	c := readConfig()
	c.Store = h
	writeConfig(c)
	return n, nil
}

func storageState() map[string]any {
	c := readConfig()
	host, _ := os.Hostname()
	r := map[string]any{"places": storages(), "store": c.Store, "sync": c.Sync, "pc": host, "dir": projectDir(), "ok": true, "syncOk": true}
	if c.Store != "" {
		r["storeName"], r["ok"] = storageName(c.Store), placeDir("drive") != ""
	} else if d := placeDir("drive"); d != "" {
		r["storeName"], r["legacy"] = "Google Drive", d
	}
	if c.Sync != "" {
		r["syncName"], r["syncOk"] = storageName(c.Sync), isDir(filepath.Dir(c.Sync))
	}
	return r
}

func storageRoutes(m *http.ServeMux, api func(int64, func([]byte, *http.Request) any) http.HandlerFunc) {
	m.HandleFunc("POST /api/store", api(1<<16, func(b []byte, _ *http.Request) any {
		var q struct {
			What string  `json:"what"`
			Base *string `json:"base"`
			Copy bool    `json:"copy"`
			Open string  `json:"open"`
		}
		json.Unmarshal(b, &q)
		var n int
		var err error
		if q.Base != nil && (q.What == "maq" || q.What == "par") {
			n, err = setStorage(q.What, *q.Base, q.Copy)
		}
		c := readConfig()
		if q.Open == "maq" && c.Store != "" {
			openDir(c.Store)
		} else if q.Open == "par" && c.Sync != "" {
			openDir(filepath.Dir(c.Sync))
		} else if q.Open == "pc" {
			os.MkdirAll(projectDir(), 0o755)
			openDir(projectDir())
		}
		r := storageState()
		r["copied"] = n
		if err != nil {
			r["err"] = err.Error()
		}
		return r
	}))
	m.HandleFunc("POST /api/storepick", api(1<<16, func([]byte, *http.Request) any {
		if !pickMu.TryLock() {
			return map[string]any{"err": "la fenêtre de choix est déjà ouverte"}
		}
		defer pickMu.Unlock()
		p := pickFolder("Choisis un dossier : FAISCEAU y sera créé. Si tu as déjà un dossier FAISCEAU, choisis-le.")
		used := false
		if p != "" {
			_, err := os.Stat(filepath.Join(homeOf(p), parName, syncName))
			used = err == nil
		}
		return map[string]any{"base": p, "used": used, "name": storageName(p)}
	}))
	m.HandleFunc("POST /api/fonts", api(1<<16, func([]byte, *http.Request) any {
		out := []string{}
		es, _ := os.ReadDir(fontDir())
		for _, e := range es {
			if fontOK(e.Name(), nil) && e.Type().IsRegular() {
				out = append(out, e.Name())
			}
		}
		return map[string]any{"files": out}
	}))
	m.HandleFunc("POST /api/fontsave", api(30<<20, func(b []byte, r *http.Request) any {
		n := r.URL.Query().Get("name")
		if !fontOK(n, b) {
			return map[string]any{"err": "ce fichier n'est pas une police"}
		}
		if os.MkdirAll(fontDir(), 0o755) != nil || saveFile(filepath.Join(fontDir(), n), b) != nil {
			return map[string]any{"err": "police non enregistrée"}
		}
		return map[string]any{"ok": true}
	}))
	m.HandleFunc("POST /api/fontget", api(1<<16, func(b []byte, _ *http.Request) any {
		var q struct {
			Name string `json:"name"`
		}
		json.Unmarshal(b, &q)
		if !fontOK(q.Name, nil) {
			return map[string]any{"err": "nom refusé"}
		}
		f, err := os.ReadFile(filepath.Join(fontDir(), q.Name))
		if err != nil || !fontOK(q.Name, f) {
			return map[string]any{"err": "police illisible"}
		}
		return map[string]any{"data": base64.StdEncoding.EncodeToString(f)}
	}))
}
