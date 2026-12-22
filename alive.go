package main

import (
	"bytes"
	"net/http"
	"sync"
	"time"
)

// firstPage : temps laissé à la page pour s'ouvrir. idle : silence de la page au bout duquel la fenêtre est considérée fermée.
var firstPage, idle = 2 * time.Minute, 45 * time.Second

// contact suit les échanges avec la page : tant qu'elle parle au programme, celui-ci reste en service,
// même si le processus Edge lancé au départ s'est terminé (Edge déjà actif en arrière-plan).
type contact struct {
	sync.Mutex
	open  int
	last  time.Time
	first bool
}

var alive = &contact{}

func (c *contact) touch() {
	c.Lock()
	c.last = time.Now()
	c.Unlock()
}

func (c *contact) track(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Lock()
		c.open++
		c.first = true
		c.Unlock()
		defer func() {
			c.Lock()
			c.open--
			c.last = time.Now()
			c.Unlock()
		}()
		h.ServeHTTP(w, r)
	})
}

func (c *contact) waitIdle() {
	for ; ; time.Sleep(300 * time.Millisecond) {
		c.Lock()
		limit := idle
		if !c.first {
			limit = firstPage
		}
		done := c.open == 0 && time.Since(c.last) > limit
		c.Unlock()
		if done {
			return
		}
	}
}

// running dit si c'est bien Faisceau qui répond à cette adresse.
func running(url string) bool {
	r, _ := http.NewRequest("POST", url+"api/ping", bytes.NewReader([]byte("{}")))
	r.Header.Set("X-Faisceau", "1")
	res, err := (&http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{}}).Do(r)
	if err != nil {
		return false
	}
	res.Body.Close()
	return res.StatusCode == 200
}
