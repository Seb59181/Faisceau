package main

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// Fenêtre de Faisceau, et transfert des données depuis l'ancienne fenêtre Edge (jusqu'à la 3.10).

//go:embed transfert.html
var transferPage []byte

func init() { runtime.LockOSThread() } // la fenêtre Windows doit vivre sur le fil principal

func transferFile() string { return filepath.Join(filepath.Dir(configPath()), "transfert.json") }

func pendingTransfer() bool { _, err := os.Stat(transferFile()); return err == nil }

// edgeProfile : des projets sont encore dans l'ancienne fenêtre Edge.
func edgeProfile() bool {
	d := filepath.Dir(configPath())
	fi, err := os.Stat(filepath.Join(d, "fenetre", "Default"))
	return err == nil && fi.IsDir()
}

// migrating : la page ouverte dans Edge doit transférer ses données puis passer dans la fenêtre Faisceau.
func migrating() bool {
	return fakeWindow == nil && !usingNative && !readConfig().Native && nativeVersion() != ""
}

func windowRoutes(m *http.ServeMux, api func(int64, func([]byte, *http.Request) any) http.HandlerFunc) {
	m.HandleFunc("POST /api/info", api(1<<16, func([]byte, *http.Request) any { return info() }))
	m.HandleFunc("POST /api/window", api(maxBackup, func(b []byte, r *http.Request) any {
		native := r.URL.Query().Get("native") == "1"
		if native {
			if v := nativeVersion(); v == "" {
				return map[string]string{"err": "WebView2 n'est pas installé sur ce PC"}
			}
		}
		if !json.Valid(b) || saveFile(transferFile(), b) != nil {
			return map[string]string{"err": "données non enregistrées"}
		}
		c := readConfig()
		c.Native = native
		writeConfig(c)
		go func() {
			time.Sleep(700 * time.Millisecond)
			laserOff()
			server.Close()
			if restart(0) == nil {
				os.Exit(0)
			}
			c.Native = !native
			writeConfig(c)
			os.Remove(transferFile())
			os.Exit(1)
		}()
		return map[string]bool{"ok": true}
	}))
	m.HandleFunc("POST /api/transfer", api(1<<16, func([]byte, *http.Request) any {
		b, err := os.ReadFile(transferFile())
		if err != nil || !json.Valid(b) {
			return nil
		}
		return json.RawMessage(b)
	}))
	m.HandleFunc("POST /api/transferdone", api(1<<16, func([]byte, *http.Request) any {
		os.Remove(transferFile())
		return map[string]bool{"ok": true}
	}))
}

func info() map[string]any {
	exe, _ := os.Executable()
	ps, err := listPorts()
	e := ""
	if err != nil {
		e = err.Error()
	}
	return map[string]any{"version": version(), "systeme": osVersion(), "programme": exe, "fenetreFaisceau": usingNative, "webview2": nativeVersion(), "ports": ps, "erreurPorts": e, "note": readConfig().Note, "sauvegardes": backupDir()}
}
