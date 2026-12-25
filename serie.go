package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"go.bug.st/serial"
	"go.bug.st/serial/enumerator"
)

// Liaison USB tenue par Faisceau : la page lit un flux continu et envoie des octets, comme avec un port du navigateur.

type link struct {
	p     serial.Port
	id    string
	dead  chan struct{}
	close sync.Once
	taken atomic.Bool
}

func (l *link) end() {
	l.close.Do(func() {
		if busy.Swap(false) { // un travail tournait : réinitialisation GRBL, le laser s'éteint
			l.p.Write([]byte{0x18})
			l.p.Drain()
		}
		close(l.dead)
		l.p.Close()
	})
}

var (
	usbMu sync.Mutex
	usb   *link
	seq   atomic.Int64
	busy  atomic.Bool // un travail est en cours (dit par la page)
)

// anyPort n'est modifié que par les essais (port simulé, absent de la liste du système).
var anyPort bool

type portInfo struct {
	Name string `json:"name"`
	Desc string `json:"desc"`
	usb  bool
}

func listPorts() ([]portInfo, error) {
	var out []portInfo
	ds, err := enumerator.GetDetailedPortsList()
	if err == nil {
		for _, d := range ds {
			desc := d.Product
			if d.IsUSB && desc == "" {
				desc = "USB " + d.VID + ":" + d.PID
			}
			out = append(out, portInfo{d.Name, desc, d.IsUSB})
		}
	} else {
		ns, e := serial.GetPortsList()
		if e != nil {
			return nil, e
		}
		for _, n := range ns {
			out = append(out, portInfo{n, "", false})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].usb && !out[j].usb }) // l'USB d'abord
	return out, nil
}

func openPort(name string, baud int) (*link, error) {
	ok := anyPort
	ps, err := listPorts()
	for _, p := range ps {
		ok = ok || p.Name == name
	}
	if !ok {
		if err != nil {
			return nil, err
		}
		return nil, errors.New("ce port n'existe plus : rebranche le câble")
	}
	if baud < 1200 || baud > 4000000 {
		return nil, errors.New("vitesse invalide")
	}
	usbMu.Lock()
	defer usbMu.Unlock()
	if usb != nil {
		usb.end()
		usb = nil
	}
	p, err := serial.Open(name, &serial.Mode{BaudRate: baud, DataBits: 8, Parity: serial.NoParity, StopBits: serial.OneStopBit})
	if err != nil {
		var pe *serial.PortError
		if errors.As(err, &pe) && pe.Code() == serial.PortBusy {
			return nil, errors.New("le port est déjà utilisé par un autre logiciel : ferme-le")
		}
		return nil, err
	}
	p.SetReadTimeout(200 * time.Millisecond)
	usb = &link{p: p, id: fmt.Sprint(time.Now().UnixNano(), "-", seq.Add(1)), dead: make(chan struct{})}
	return usb, nil
}

func current(id string) *link {
	usbMu.Lock()
	defer usbMu.Unlock()
	if usb != nil && usb.id == id {
		return usb
	}
	return nil
}

// laserOff coupe le laser (réinitialisation GRBL) avant que le programme ne s'arrête.
func laserOff() {
	defer plugOff() // après le laser, l'air
	usbMu.Lock()
	defer usbMu.Unlock()
	if usb != nil {
		usb.end()
		usb = nil
	}
}

func serialRoutes(m *http.ServeMux, api func(int64, func([]byte, *http.Request) any) http.HandlerFunc) {
	fail := func(e error) any { return map[string]string{"err": e.Error()} }
	m.HandleFunc("POST /api/serial/list", api(1<<16, func([]byte, *http.Request) any {
		ps, err := listPorts()
		if err != nil {
			return fail(err)
		}
		return map[string]any{"ports": ps}
	}))
	m.HandleFunc("POST /api/serial/open", api(1<<16, func(b []byte, _ *http.Request) any {
		var q struct {
			Name string `json:"name"`
			Baud int    `json:"baud"`
		}
		json.Unmarshal(b, &q)
		l, err := openPort(q.Name, q.Baud)
		if err != nil {
			return fail(err)
		}
		return map[string]string{"id": l.id}
	}))
	m.HandleFunc("POST /api/serial/close", api(1<<16, func(b []byte, _ *http.Request) any {
		var q struct {
			ID string `json:"id"`
		}
		json.Unmarshal(b, &q)
		if l := current(q.ID); l != nil {
			l.end()
		}
		return map[string]bool{"ok": true}
	}))
	m.HandleFunc("POST /api/busy", api(1<<16, func(b []byte, _ *http.Request) any {
		var q struct {
			On bool `json:"on"`
		}
		json.Unmarshal(b, &q)
		busy.Store(q.On)
		return map[string]bool{"ok": true}
	}))
	m.HandleFunc("POST /api/serial/write", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Faisceau") != "1" {
			http.Error(w, "refusé", http.StatusForbidden)
			return
		}
		l := current(r.URL.Query().Get("id"))
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if l == nil || err != nil {
			http.Error(w, "port fermé", http.StatusGone)
			return
		}
		for len(b) > 0 {
			n, err := l.p.Write(b)
			if err != nil || n == 0 {
				l.end()
				http.Error(w, "port fermé", http.StatusGone)
				return
			}
			b = b[n:]
		}
		w.WriteHeader(http.StatusOK)
	})
	m.HandleFunc("POST /api/serial/read", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Faisceau") != "1" {
			http.Error(w, "refusé", http.StatusForbidden)
			return
		}
		l := current(r.URL.Query().Get("id"))
		if l == nil || !l.taken.CompareAndSwap(false, true) {
			http.Error(w, "port fermé", http.StatusGone)
			return
		}
		defer l.end() // la page est partie ou le câble est débranché
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		f := http.NewResponseController(w)
		w.WriteHeader(http.StatusOK)
		f.Flush()
		buf := make([]byte, 4096)
		for {
			n, err := l.p.Read(buf)
			if n > 0 {
				if _, e := w.Write(buf[:n]); e != nil || f.Flush() != nil {
					return
				}
			}
			if err != nil {
				return
			}
			select {
			case <-l.dead:
				return
			case <-r.Context().Done():
				return
			default:
			}
		}
	})
}
