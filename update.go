package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// Mise à jour au lancement : latest.json (dernière version publiée) → téléchargement → vérification → remplacement.

//go:embed maj.html
var updPage []byte

// releases est une variable pour que les essais automatiques puissent viser un serveur local (voir base_test_tag.go).
var releases = "https://github.com/Seb59181/Faisceau/releases"

// fakeWindow remplace Edge/Chrome pendant les essais automatiques.
var fakeWindow func() *window_

const maxExe = 80 << 20

type window_ struct {
	native bool
	pid    int
	wait   func()
}

var (
	pageVer = regexp.MustCompile(`const APP_VERSION='(\d+\.\d+(?:\.\d+)?)'`)
	verRe   = regexp.MustCompile(`^\d{1,4}\.\d{1,4}(\.\d{1,4})?$`)
	shaRe   = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

func version() string {
	if m := pageVer.FindSubmatch(page); m != nil {
		return string(m[1])
	}
	return "0.0"
}

func newer(a, b string) bool {
	A, B := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < 3; i++ {
		x, y := 0, 0
		if i < len(A) {
			x, _ = strconv.Atoi(A[i])
		}
		if i < len(B) {
			y, _ = strconv.Atoi(B[i])
		}
		if x != y {
			return x > y
		}
	}
	return false
}

/* ----- réglages du lanceur ----- */

type config struct {
	NoUpdate bool   `json:"noUpdate"`
	Native   bool   `json:"native,omitempty"`
	Backup   string `json:"backup,omitempty"`
	Note     string `json:"note,omitempty"`
	Sync     string `json:"sync,omitempty"`
	Store    string `json:"store,omitempty"` // dossier FAISCEAU des dessins
	HaURL    string `json:"haUrl,omitempty"`
	HaToken  string `json:"haToken,omitempty"` // chiffré par Windows
}

func configPath() string {
	d, err := os.UserCacheDir() // %LOCALAPPDATA% sous Windows
	if err != nil {
		return ""
	}
	return filepath.Join(d, "Faisceau", "lanceur.json")
}

func readConfig() (c config) {
	if b, err := os.ReadFile(configPath()); err == nil {
		json.Unmarshal(b, &c)
	}
	return
}

func writeConfig(c config) {
	os.MkdirAll(filepath.Dir(configPath()), 0o755)
	b, _ := json.Marshal(c)
	os.WriteFile(configPath(), b, 0o644)
}

func note(s string) {
	c := readConfig()
	c.Note = s
	writeConfig(c)
}

/* ----- recherche ----- */

type update struct {
	Version string `json:"version"`
	Sha     string `json:"sha256"`
	Size    int64  `json:"size"`
	Notes   string `json:"notes"`
	got     atomic.Int64
	state   atomic.Value
}

func get(url string, timeout time.Duration) (*http.Response, error) {
	c := http.Client{Timeout: timeout, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 5 || (r.URL.Scheme != "https" && strings.HasPrefix(releases, "https:")) {
			return errors.New("redirection refusée")
		}
		return nil
	}}
	res, err := c.Get(url)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != 200 {
		res.Body.Close()
		return nil, fmt.Errorf("réponse %d", res.StatusCode)
	}
	return res, nil
}

// checkUpdate renvoie la version à installer, ou nil. Ne bloque jamais plus de quelques secondes.
func checkUpdate() *update {
	if readConfig().NoUpdate {
		return nil
	}
	u, _ := findUpdate()
	return u
}

// findUpdate cherche une version plus récente. L'erreur n'est renvoyée que si la recherche n'a pas pu se faire.
func findUpdate() (*update, error) {
	c := readConfig()
	res, err := get(releases+"/latest/download/latest.json", 4*time.Second)
	if err != nil {
		return nil, err // hors ligne ou aucune version publiée : on démarre normalement
	}
	defer res.Body.Close()
	u := &update{}
	if json.NewDecoder(io.LimitReader(res.Body, 1<<16)).Decode(u) != nil || !verRe.MatchString(u.Version) || !shaRe.MatchString(u.Sha) || u.Size <= 0 || u.Size > maxExe {
		return nil, errors.New("description de version illisible")
	}
	if !newer(u.Version, version()) {
		if c.Note != "" {
			note("")
		}
		return nil, nil
	}
	u.state.Store("téléchargement")
	return u, nil
}

/* ----- installation ----- */

func paths() (exe, next, old string, err error) {
	if exe, err = os.Executable(); err != nil {
		return
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return
	}
	return exe, exe + ".nouveau", exe + ".ancien", nil
}

func (u *update) Write(b []byte) (int, error) { u.got.Add(int64(len(b))); return len(b), nil }

// install télécharge et vérifie l'exécutable, puis le met à la place de l'actuel. L'ancien est gardé jusqu'au lancement suivant.
func (u *update) install() (err error) {
	defer func() {
		if err != nil {
			u.state.Store("échec")
			note("Dernière mise à jour (" + u.Version + ") non installée : " + err.Error() + ".")
		} else {
			u.state.Store("redémarrage")
			note("")
		}
	}()
	exe, next, old, err := paths()
	if err != nil {
		return err
	}
	os.Remove(next)
	f, err := os.OpenFile(next, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return errors.New("Faisceau n'a pas le droit d'écrire dans son dossier, déplace-le par exemple dans Documents")
	}
	defer os.Remove(next)
	res, err := get(releases+"/download/v"+u.Version+"/Faisceau.exe", 5*time.Minute)
	if err != nil {
		f.Close()
		return errors.New("téléchargement impossible")
	}
	defer res.Body.Close()
	sum := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, sum, u), io.LimitReader(res.Body, u.Size+1))
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return errors.New("téléchargement interrompu")
	}
	if n != u.Size || hex.EncodeToString(sum.Sum(nil)) != u.Sha {
		return errors.New("fichier téléchargé incomplet ou modifié, refusé")
	}
	u.state.Store("installation")
	os.Remove(old)
	if err = os.Rename(exe, old); err != nil {
		return errors.New("remplacement du programme refusé par Windows")
	}
	if err = os.Rename(next, exe); err != nil {
		os.Rename(old, exe)
		return errors.New("remplacement du programme refusé par Windows")
	}
	return nil
}

// restart lance la nouvelle version, qui reprend la fenêtre déjà ouverte.
func restart(pid int) error {
	exe, _, _, err := paths()
	if err != nil {
		return err
	}
	// les chemins des fichiers glissés sur l'icône sont conservés
	args := append([]string{fmt.Sprintf("--reprise=%d", pid)}, os.Args[1:]...)
	cmd := exec.Command(exePath(exe), args...)
	cmd.Dir, _ = os.Getwd()
	if err := cmd.Start(); err != nil {
		return err
	}
	dead := make(chan struct{})
	go func() { cmd.Wait(); close(dead) }()
	for i := 0; i < 60; i++ { // on ne s'efface que si la nouvelle version répond
		select {
		case <-dead:
			return errors.New("la nouvelle version ne démarre pas")
		case <-time.After(150 * time.Millisecond):
		}
		r, _ := http.NewRequest("POST", fmt.Sprintf("http://127.0.0.1:%d/api/ping", port), strings.NewReader("{}"))
		r.Header.Set("X-Faisceau", "1")
		if res, err := (&http.Client{Timeout: time.Second, Transport: &http.Transport{}}).Do(r); err == nil {
			res.Body.Close()
			if res.StatusCode == 200 {
				return nil
			}
		}
	}
	cmd.Process.Kill()
	return errors.New("la nouvelle version ne répond pas")
}

// exePath : après le renommage, os.Executable peut encore désigner l'ancien nom selon le système.
func exePath(p string) string { return strings.TrimSuffix(p, ".ancien") }

// rollback remet la version précédente en place.
func rollback() {
	exe, _, _, err := paths()
	if err != nil {
		return
	}
	exe = exePath(exe)
	for i := 0; i < 20; i++ {
		os.Remove(exe)
		if os.Rename(exe+".ancien", exe) == nil {
			break
		}
		time.Sleep(150 * time.Millisecond)
	}
	c := readConfig()
	c.Note = "La dernière mise à jour n'a pas démarré : la version précédente a été remise en place."
	writeConfig(c)
}

func cleanOld() {
	if _, next, old, err := paths(); err == nil {
		os.Remove(next)
		os.Remove(old)
	}
}

func takeover() (int, bool) {
	if len(os.Args) > 1 {
		if v, ok := strings.CutPrefix(os.Args[1], "--reprise="); ok {
			n, _ := strconv.Atoi(v)
			return n, true
		}
	}
	return 0, false
}

// updateMux : l'écran affiché dans la fenêtre pendant la mise à jour.
func updateMux(host string, u *update) http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(updPage)
	})
	m.HandleFunc("GET /etat", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"v": u.Version, "de": version(), "pct": u.got.Load() * 100 / u.Size, "etat": u.state.Load(), "notes": u.Notes})
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.Error(w, "refusé", http.StatusForbidden)
			return
		}
		m.ServeHTTP(w, r)
	})
}

/* ----- mise à jour demandée depuis la page ----- */

// lookup : ce que la page demande à chaque ouverture de fenêtre, y compris quand Faisceau tournait déjà.
func lookup() any {
	if readConfig().NoUpdate || busy.Load() {
		return map[string]string{}
	}
	u, err := findUpdate()
	if err != nil {
		return map[string]string{"err": "hors ligne"}
	}
	if u == nil {
		return map[string]string{}
	}
	return map[string]string{"v": u.Version}
}

var (
	live      atomic.Pointer[update]
	server    *http.Server
	windowPID int
)

func serve(ln net.Listener, addr string) {
	server = &http.Server{Handler: alive.track(localMux(addr))}
	go server.Serve(ln)
}

func updateNow(addr string) any {
	if busy.Load() { // jamais pendant une gravure, même demandée depuis une autre fenêtre
		return map[string]string{"err": "Un travail est en cours : mise à jour après la fin."}
	}
	if u := live.Load(); u != nil && u.state.Load() != "échec" {
		return map[string]string{"v": u.Version} // déjà en cours
	}
	u, err := findUpdate()
	if err != nil {
		return map[string]string{"err": "Pas de connexion à GitHub : réessaie plus tard."}
	}
	if u == nil {
		return map[string]string{}
	}
	live.Store(u)
	go func() {
		if u.install() != nil {
			return
		}
		time.Sleep(600 * time.Millisecond) // laisse la page lire « redémarrage »
		laserOff()
		server.Close()
		if restart(windowPID) == nil {
			os.Exit(0)
		}
		rollback()
		u.state.Store("échec")
		if ln, err := relisten(addr); err == nil {
			serve(ln, addr)
		} else {
			os.Exit(1)
		}
	}()
	return map[string]string{"v": u.Version}
}
