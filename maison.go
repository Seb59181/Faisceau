package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Commande directe d'une prise par l'API de Home Assistant. Le jeton reste dans le lanceur : la page ne peut pas le relire.

var (
	entityName = regexp.MustCompile(`^(switch|light|fan|input_boolean)\.[a-z0-9_]+$`)
	haClient   = &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

	plugMu   sync.Mutex // une commande à la fois, dans l'ordre
	plugOn   string     // prise allumée par Faisceau
	plugSeen time.Time
	plugWait = 100 * time.Second // sans nouvelles de la page, on coupe
)

func haSet(raw, token string) error {
	raw = strings.TrimRight(strings.TrimSpace(raw), "/")
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return errors.New("adresse invalide, par exemple http://192.168.1.10:8123")
	}
	raw = u.Scheme + "://" + u.Host
	c := readConfig()
	token = strings.TrimSpace(token)
	if token == "" {
		if c.HaToken == "" {
			return errors.New("colle d'abord un jeton d'accès")
		}
		if c.HaURL != raw { // un jeton n'est jamais envoyé à une autre adresse que la sienne
			return errors.New("l'adresse a changé : colle de nouveau le jeton")
		}
		return nil
	}
	b, err := protect([]byte(token))
	if err != nil {
		return errors.New("le jeton n'a pas pu être protégé")
	}
	c.HaURL, c.HaToken = raw, base64.StdEncoding.EncodeToString(b)
	writeConfig(c)
	return nil
}

func haCall(method, path string, body any) ([]byte, error) {
	c := readConfig()
	if c.HaURL == "" || c.HaToken == "" {
		return nil, errors.New("Home Assistant n'est pas encore connecté")
	}
	b, _ := base64.StdEncoding.DecodeString(c.HaToken)
	token, err := unprotect(b)
	if err != nil {
		return nil, errors.New("jeton illisible sur ce PC : colle-le de nouveau")
	}
	var rd io.Reader
	if body != nil {
		j, _ := json.Marshal(body)
		rd = bytes.NewReader(j)
	}
	q, err := http.NewRequest(method, c.HaURL+path, rd)
	if err != nil {
		return nil, errors.New("adresse invalide")
	}
	q.Header.Set("Authorization", "Bearer "+string(token))
	q.Header.Set("Content-Type", "application/json")
	r, err := haClient.Do(q)
	if err != nil {
		return nil, errors.New("Home Assistant ne répond pas")
	}
	defer r.Body.Close()
	out, err := io.ReadAll(io.LimitReader(r.Body, 32<<20))
	switch {
	case r.StatusCode == 401 || r.StatusCode == 403:
		return nil, errors.New("jeton refusé par Home Assistant")
	case r.StatusCode == 404:
		return nil, errors.New("prise introuvable dans Home Assistant")
	case r.StatusCode != 200 && r.StatusCode != 201:
		return nil, fmt.Errorf("Home Assistant a répondu %d", r.StatusCode)
	case err != nil:
		return nil, errors.New("réponse interrompue")
	}
	return out, nil
}

type haState struct {
	ID    string `json:"entity_id"`
	State string `json:"state"`
	Attr  struct {
		Name string `json:"friendly_name"`
	} `json:"attributes"`
}

func haPlugs() ([]map[string]string, error) {
	b, err := haCall("GET", "/api/states", nil)
	if err != nil {
		return nil, err
	}
	var all []haState
	if json.Unmarshal(b, &all) != nil {
		return nil, errors.New("ce n'est pas la réponse de Home Assistant")
	}
	out := []map[string]string{}
	for _, s := range all {
		if entityName.MatchString(s.ID) {
			n := s.Attr.Name
			if n == "" {
				n = s.ID
			}
			out = append(out, map[string]string{"id": s.ID, "name": n, "state": s.State})
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i]["name"]) < strings.ToLower(out[j]["name"]) })
	return out, nil
}

// plugSet commande la prise puis attend que Home Assistant confirme son nouvel état.
func plugSet(id string, on bool) error {
	if !entityName.MatchString(id) {
		return errors.New("choisis une prise")
	}
	plugMu.Lock()
	defer plugMu.Unlock()
	return plugDo(id, on)
}

func plugDo(id string, on bool) error {
	word := map[bool]string{true: "on", false: "off"}[on]
	if on { // noté avant : si la confirmation se perd, la prise sera quand même coupée
		plugOn, plugSeen = id, time.Now()
	}
	if _, err := haCall("POST", "/api/services/homeassistant/turn_"+word, map[string]string{"entity_id": id}); err != nil {
		return err
	}
	last := ""
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(150 * time.Millisecond) {
		b, err := haCall("GET", "/api/states/"+id, nil)
		if err != nil {
			return err
		}
		var s haState
		json.Unmarshal(b, &s)
		if last = s.State; last == word {
			if !on && plugOn == id {
				plugOn = ""
			}
			return nil
		}
		if last == "unavailable" {
			return errors.New("la prise est injoignable (débranchée ou hors de portée)")
		}
	}
	return errors.New("la prise n'a pas confirmé")
}

// plugOff coupe la prise restée allumée quand Faisceau s'arrête.
func plugOff() {
	plugMu.Lock()
	defer plugMu.Unlock()
	if plugOn != "" {
		plugDo(plugOn, false)
	}
}

// plugWatch coupe la prise si la page ne donne plus signe de vie, et réessaie si l'arrêt a échoué.
func plugWatch() {
	for range time.Tick(5 * time.Second) {
		plugMu.Lock()
		if plugOn != "" && time.Since(plugSeen) > plugWait {
			if plugDo(plugOn, false) != nil {
				plugSeen = time.Now().Add(20*time.Second - plugWait) // nouvel essai dans 20 s
			}
		}
		plugMu.Unlock()
	}
}

func haRoutes(m *http.ServeMux, api func(int64, func([]byte, *http.Request) any) http.HandlerFunc) {
	go plugWatch()
	state := func(err error) map[string]any {
		c := readConfig()
		r := map[string]any{"url": c.HaURL, "ok": c.HaToken != ""}
		if err != nil {
			r["err"] = err.Error()
		}
		return r
	}
	m.HandleFunc("POST /api/ha/state", api(1<<16, func([]byte, *http.Request) any { return state(nil) }))
	m.HandleFunc("POST /api/ha/connect", api(1<<16, func(b []byte, _ *http.Request) any {
		var q struct {
			URL   string `json:"url"`
			Token string `json:"token"`
		}
		json.Unmarshal(b, &q)
		old := readConfig()
		if err := haSet(q.URL, q.Token); err != nil {
			return state(err)
		}
		l, err := haPlugs()
		if err != nil {
			if q.Token != "" { // ne pas remplacer une connexion qui marchait
				c := readConfig()
				c.HaURL, c.HaToken = old.HaURL, old.HaToken
				writeConfig(c)
			}
			return state(err)
		}
		r := state(nil)
		r["plugs"] = l
		return r
	}))
	m.HandleFunc("POST /api/ha/forget", api(1<<16, func([]byte, *http.Request) any {
		plugOff()
		c := readConfig()
		c.HaURL, c.HaToken = "", ""
		writeConfig(c)
		return state(nil)
	}))
	m.HandleFunc("POST /api/ha/plug", api(1<<16, func(b []byte, _ *http.Request) any {
		var q struct {
			ID string `json:"id"`
			On bool   `json:"on"`
		}
		json.Unmarshal(b, &q)
		if err := plugSet(q.ID, q.On); err != nil {
			return map[string]any{"err": err.Error()}
		}
		return map[string]any{"ok": true}
	}))
	m.HandleFunc("POST /api/ha/alive", api(1<<16, func([]byte, *http.Request) any {
		if plugMu.TryLock() {
			plugSeen = time.Now()
			plugMu.Unlock()
		}
		return map[string]any{"ok": true}
	}))
}
