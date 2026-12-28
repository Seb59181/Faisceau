// Faisceau — lanceur Windows : sert l'application en local et l'ouvre dans une fenêtre d'application Edge/Chrome.
// En option, ouvre sur le réseau local une petite page de suivi (progression, pause, arrêt), protégée par un code.
package main

import (
	"bytes"
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

//go:embed Faisceau.html
var page []byte

//go:embed suivi.html
var follow []byte

const (
	port    = 47815
	lanPort = 47816
)

// msg : un ordre du téléphone ou un fichier à ouvrir, transmis à la page.
type msg struct {
	Cmd  string `json:"cmd"`
	Name string `json:"name,omitempty"`
	Data []byte `json:"data,omitempty"`
}

type hub struct {
	sync.Mutex
	key    string
	status json.RawMessage
	at     time.Time
	cmd    chan msg
	srv    *http.Server
	url    string
	dir    string
}

var h = &hub{cmd: make(chan msg, 64)}
var keyRe = regexp.MustCompile(`^[a-z0-9]{16,40}$`)

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

// lanIP renvoie l'adresse IPv4 privée de la carte réseau utilisée par défaut.
func lanIP() string {
	if c, err := net.Dial("udp4", "192.0.2.1:9"); err == nil { // aucun paquet n'est envoyé
		defer c.Close()
		if a, ok := c.LocalAddr().(*net.UDPAddr); ok && a.IP.IsPrivate() {
			return a.IP.String()
		}
	}
	as, _ := net.InterfaceAddrs()
	for _, a := range as {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
			return n.IP.String()
		}
	}
	return ""
}

func (h *hub) stopLAN() {
	if h.srv != nil {
		h.srv.Close()
		h.srv = nil
	}
	h.url = ""
}

func (h *hub) setLAN(on bool, key string) (string, string) {
	h.Lock()
	defer h.Unlock()
	h.stopLAN()
	if !on {
		return "", ""
	}
	if !keyRe.MatchString(key) {
		return "", "Code d'accès invalide"
	}
	ip := lanIP()
	if ip == "" {
		return "", "Aucun réseau local trouvé : connecte le PC au Wi-Fi ou au câble"
	}
	var ln net.Listener
	var err error
	for i := 0; i < 10; i++ { // le port peut mettre un instant à se libérer
		if ln, err = net.Listen("tcp4", fmt.Sprintf("%s:%d", ip, lanPort)); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err != nil {
		return "", "Le port de suivi est déjà utilisé"
	}
	h.key = key
	h.srv = &http.Server{Handler: lanMux(), ReadHeaderTimeout: 5 * time.Second}
	go h.srv.Serve(ln)
	h.url = fmt.Sprintf("http://%s:%d/?k=%s", ip, lanPort, key)
	return h.url, ""
}

// lanMux : ce que le téléphone peut voir. Lecture de l'état, pause, arrêt. Rien d'autre.
func lanMux() http.Handler {
	auth := func(f http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			h.Lock()
			k := h.key
			h.Unlock()
			if subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("k")), []byte(k)) != 1 {
				time.Sleep(300 * time.Millisecond)
				http.Error(w, "Lien non valide : rescanne le QR code dans Faisceau.", http.StatusForbidden)
				return
			}
			w.Header().Set("Referrer-Policy", "no-referrer")
			f(w, r)
		}
	}
	m := http.NewServeMux()
	m.HandleFunc("GET /{$}", auth(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(follow)
	}))
	m.HandleFunc("GET /state", auth(func(w http.ResponseWriter, r *http.Request) {
		h.Lock()
		st, age := h.status, time.Since(h.at).Seconds()
		h.Unlock()
		if st == nil {
			st, age = json.RawMessage("null"), 999
		}
		writeJSON(w, map[string]any{"age": age, "s": st})
	}))
	m.HandleFunc("POST /cmd", auth(func(w http.ResponseWriter, r *http.Request) {
		c := r.URL.Query().Get("c")
		if c != "pause" && c != "stop" {
			http.Error(w, "commande inconnue", http.StatusBadRequest)
			return
		}
		h.Lock()
		fresh := time.Since(h.at) < 8*time.Second
		h.Unlock()
		if !fresh { // sinon la demande serait exécutée plus tard, sur un autre travail
			http.Error(w, "Faisceau ne répond pas", http.StatusServiceUnavailable)
			return
		}
		select {
		case h.cmd <- msg{Cmd: c}:
			writeJSON(w, map[string]bool{"ok": true})
		default:
			http.Error(w, "Faisceau ne répond pas", http.StatusServiceUnavailable)
		}
	}))
	return m
}

// localMux : l'application elle-même, accessible seulement depuis ce PC.
func localMux(host string) http.Handler {
	api := func(max int64, f func(b []byte, r *http.Request) any) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Faisceau") != "1" {
				http.Error(w, "refusé", http.StatusForbidden)
				return
			}
			b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, max))
			if err != nil {
				http.Error(w, "trop long", http.StatusRequestEntityTooLarge)
				return
			}
			writeJSON(w, f(b, r))
		}
	}
	m := http.NewServeMux()
	m.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if pendingTransfer() {
			w.Write(transferPage)
			return
		}
		w.Write(page)
	})
	m.HandleFunc("POST /api/ping", api(1<<16, func([]byte, *http.Request) any {
		return map[string]any{"app": "faisceau", "native": usingNative, "move": migrating()}
	}))
	m.HandleFunc("POST /api/version", api(1<<16, func([]byte, *http.Request) any { return map[string]string{"v": version()} }))
	m.HandleFunc("POST /api/check", api(1<<16, func([]byte, *http.Request) any { return lookup() }))
	m.HandleFunc("POST /api/update", api(1<<16, func([]byte, *http.Request) any { return updateNow(host) }))
	m.HandleFunc("POST /api/updstate", api(1<<16, func([]byte, *http.Request) any {
		s := map[string]any{"version": version(), "etat": "", "pct": 0, "note": readConfig().Note}
		if u := live.Load(); u != nil {
			s["etat"], s["pct"] = u.state.Load(), u.got.Load()*100/u.Size
		}
		return s
	}))
	serialRoutes(m, api)
	backupRoutes(m, api)
	syncRoutes(m, api)
	haRoutes(m, api)
	windowRoutes(m, api)
	projectRoutes(m, api)
	storageRoutes(m, api)
	m.HandleFunc("POST /api/config", api(1<<16, func(b []byte, _ *http.Request) any {
		var q struct {
			Set  bool `json:"set"`
			Auto bool `json:"auto"`
		}
		json.Unmarshal(b, &q)
		c := readConfig()
		if q.Set {
			c.NoUpdate = !q.Auto
			writeConfig(c)
		}
		return map[string]any{"auto": !c.NoUpdate, "note": c.Note}
	}))
	m.HandleFunc("POST /api/lan", api(1<<16, func(b []byte, _ *http.Request) any {
		var q struct {
			On bool   `json:"on"`
			K  string `json:"k"`
		}
		json.Unmarshal(b, &q)
		u, e := h.setLAN(q.On, q.K)
		return map[string]string{"url": u, "err": e}
	}))
	m.HandleFunc("POST /api/status", api(1<<16, func(b []byte, _ *http.Request) any {
		if json.Valid(b) {
			h.Lock()
			h.status, h.at = append(json.RawMessage(nil), b...), time.Now()
			h.Unlock()
		}
		return map[string]bool{"ok": true}
	}))
	m.HandleFunc("POST /api/next", api(1<<16, func(_ []byte, r *http.Request) any {
		select {
		case c := <-h.cmd:
			return c
		case <-r.Context().Done():
		case <-time.After(25 * time.Second):
		}
		return msg{}
	}))
	m.HandleFunc("POST /api/open", api(120<<20, func(b []byte, _ *http.Request) any { // fichier envoyé par une autre application du PC
		var q msg
		if json.Unmarshal(b, &q) != nil || !accepted(q.Name) || len(q.Data) == 0 {
			return map[string]string{"err": "fichier non pris en charge"}
		}
		return map[string]bool{"ok": h.file(q.Name, q.Data)}
	}))
	m.HandleFunc("POST /api/folder", api(1<<16, func(b []byte, _ *http.Request) any {
		var q struct {
			Open bool `json:"open"`
		}
		json.Unmarshal(b, &q)
		if h.dir == "" {
			return map[string]string{"err": "dossier indisponible"}
		}
		if q.Open {
			openDir(h.dir)
		}
		return map[string]string{"path": h.dir}
	}))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host { // un autre site ne peut pas se faire passer pour l'application
			http.Error(w, "refusé", http.StatusForbidden)
			return
		}
		m.ServeHTTP(w, r)
	})
}

const maxFile = 80 << 20

func accepted(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".dxf", ".svg", ".stl", ".pdf", ".ai", ".plt", ".hpgl", ".png", ".jpg", ".jpeg", ".webp", ".bmp", ".gif", ".faisceau", ".fai", ".lbrn2", ".lbrn":
		return true
	}
	return false
}

func (h *hub) file(name string, data []byte) bool {
	select {
	case h.cmd <- msg{Cmd: "file", Name: filepath.Base(name), Data: data}:
		return true
	default:
		return false
	}
}

// watch ouvre les fichiers déposés dans le dossier de réception, puis les range dans « Importes ».
func (h *hub) watch(dir string) {
	seen := map[string]string{}
	for ; ; time.Sleep(700 * time.Millisecond) {
		es, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		now := map[string]string{}
		for _, e := range es {
			fi, err := e.Info()
			if err != nil || !fi.Mode().IsRegular() || !accepted(e.Name()) || fi.Size() == 0 || fi.Size() > maxFile {
				continue
			}
			sig := fmt.Sprint(fi.Size(), fi.ModTime().UnixNano())
			now[e.Name()] = sig
			if seen[e.Name()] != sig { // encore en cours d'écriture : on attend un tour
				continue
			}
			p := filepath.Join(dir, e.Name())
			b, err := os.ReadFile(p)
			if err != nil {
				continue
			}
			done := filepath.Join(dir, "Importes")
			os.MkdirAll(done, 0o755)
			to := filepath.Join(done, e.Name())
			if _, err := os.Stat(to); err == nil {
				ext := filepath.Ext(to)
				to = strings.TrimSuffix(to, ext) + time.Now().Format(" 2006-01-02 15.04.05") + ext
			}
			if os.Rename(p, to) == nil { // rangé d'abord : un fichier n'est jamais ouvert deux fois
				h.file(e.Name(), b)
				delete(now, e.Name())
			}
		}
		seen = now
	}
}

// argFiles lit les fichiers glissés sur l'icône ou ouverts avec Faisceau.
func argFiles() []msg {
	var out []msg
	for _, a := range os.Args[1:] {
		if fi, err := os.Stat(a); err == nil && fi.Mode().IsRegular() && fi.Size() <= maxFile && accepted(a) {
			if b, err := os.ReadFile(a); err == nil {
				out = append(out, msg{Name: filepath.Base(a), Data: b})
			}
		}
	}
	return out
}

func sendOpen(url string, f msg) bool {
	b, _ := json.Marshal(f)
	r, _ := http.NewRequest("POST", url+"api/open", bytes.NewReader(b))
	r.Header.Set("X-Faisceau", "1")
	c := http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{}}
	res, err := c.Do(r)
	if err != nil {
		return false
	}
	res.Body.Close()
	return res.StatusCode == 200
}

func main() {
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	url := "http://" + addr + "/"
	window, taken := takeover() // fenêtre déjà ouverte par la version précédente, juste après une mise à jour
	ln, err := net.Listen("tcp", addr)
	for i := 0; err != nil && taken && i < 50; i++ {
		time.Sleep(100 * time.Millisecond)
		ln, err = net.Listen("tcp", addr)
	}
	if err != nil && !running(url) { // un autre programme occupe le port : inutile d'ouvrir une fenêtre vide
		if ln, err = relisten(addr); err != nil && !running(url) {
			alert("Faisceau", "Faisceau ne peut pas démarrer : un autre programme utilise le port local 47815, ou Windows le réserve.\n\nRedémarre le PC et relance Faisceau. Si le message revient, envoie-en une capture.")
			return
		}
	}
	if err != nil { // déjà lancé : on transmet les fichiers ou on ouvre une fenêtre de plus
		fs, ok := argFiles(), true
		for _, f := range fs {
			ok = sendOpen(url, f) && ok
		}
		if (len(fs) == 0 || !ok) && fakeWindow != nil {
			openWindow(url)
		} else if !showExisting() && len(fs) == 0 {
			alert("Faisceau", "Faisceau est déjà ouvert.")
		}
		return
	}
	for _, f := range argFiles() {
		h.file(f.Name, f.Data)
	}
	if home, err := os.UserHomeDir(); err == nil {
		if d := filepath.Join(home, "Faisceau", "Reception"); os.MkdirAll(d, 0o755) == nil {
			h.dir = d
			go h.watch(d)
		}
	}
	alive.touch()
	if taken {
		windowPID = window
		serve(ln, addr)
		go registerVersion()
		go func() { time.Sleep(20 * time.Second); cleanOld() }()
		if window != 0 { // la fenêtre Edge de la version précédente continue avec nous
			waitPID(window)
			alive.waitIdle()
			return
		}
		showAndWait(url, nil)
		return
	}
	cleanOld()
	up := checkUpdate()
	if up == nil {
		serve(ln, addr)
		go registerVersion()
		showAndWait(url, nil)
		return
	}
	srv := &http.Server{Handler: alive.track(updateMux(addr, up))}
	go srv.Serve(ln)
	showAndWait(url, func(pid int) { // pendant que la fenêtre montre la progression
		ok := up.install() == nil
		srv.Close()
		if ok {
			if restart(pid) == nil {
				os.Exit(0) // la nouvelle version prend le relais
			}
			rollback()
		}
		ln, err := relisten(addr)
		if err != nil {
			os.Exit(1)
		}
		serve(ln, addr)
	})
}

// showAndWait ouvre la fenêtre choisie et ne rend la main que lorsqu'elle est fermée.
func showAndWait(url string, during func(pid int)) {
	var win *window_
	if fakeWindow == nil {
		c := readConfig()
		if !c.Native && !edgeProfile() { // première installation : rien à transférer
			c.Native, c.Note = true, ""
			writeConfig(c)
		}
		if c.Native {
			win = openNative(url)
		}
		if win == nil && (c.Native || nativeVersion() == "") {
			needWebView()
			os.Exit(1)
		}
	}
	if win == nil {
		win = openWindow(url)
	}
	pid := 0
	if win != nil {
		pid = win.pid
	}
	windowPID = pid
	if during != nil {
		go during(pid)
	}
	if win == nil {
		select {} // navigateur par défaut : le serveur reste actif
	}
	win.wait()
	if !win.native {
		alive.waitIdle() // Edge peut rendre la main tout de suite alors que la fenêtre reste ouverte
	}
	laserOff()
}

func relisten(addr string) (ln net.Listener, err error) {
	for i := 0; i < 50; i++ {
		if ln, err = net.Listen("tcp", addr); err == nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	return
}
