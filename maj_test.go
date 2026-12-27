//go:build essai

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func build(t *testing.T, dir, out, ver string) []byte {
	t.Helper()
	src := filepath.Join(dir, "src"+ver)
	os.MkdirAll(src, 0o755)
	if err := os.CopyFS(filepath.Join(src, "tiers"), os.DirFS("tiers")); err != nil {
		t.Fatal(err)
	}
	es, _ := os.ReadDir(".")
	for _, e := range es {
		if e.IsDir() || strings.HasSuffix(e.Name(), "_test.go") || strings.HasSuffix(e.Name(), ".exe") || strings.HasSuffix(e.Name(), ".zip") || strings.HasSuffix(e.Name(), ".syso") {
			continue
		}
		b, _ := os.ReadFile(e.Name())
		if e.Name() == "Faisceau.html" {
			b = pageVer.ReplaceAll(b, []byte("const APP_VERSION='"+ver+"'"))
		}
		os.WriteFile(filepath.Join(src, e.Name()), b, 0o644)
	}
	c := exec.Command("go", "build", "-tags", "essai", "-o", out, ".")
	c.Dir = src
	if o, err := c.CombinedOutput(); err != nil {
		t.Fatalf("compilation : %v\n%s", err, o)
	}
	b, _ := os.ReadFile(out)
	return b
}

func ask(path string) (int, map[string]any) {
	r, _ := http.NewRequest("POST", fmt.Sprintf("http://127.0.0.1:%d/api/%s", port, path), strings.NewReader("{}"))
	r.Header.Set("X-Faisceau", "1")
	res, err := (&http.Client{Timeout: time.Second, Transport: &http.Transport{}}).Do(r)
	if err != nil {
		return 0, nil
	}
	defer res.Body.Close()
	var m map[string]any
	json.NewDecoder(res.Body).Decode(&m)
	return res.StatusCode, m
}

func TestMiseAJour(t *testing.T) {
	dir := t.TempDir()
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	v1 := build(t, dir, filepath.Join(dir, "v1"+ext), "3.3")
	v2 := build(t, dir, filepath.Join(dir, "v2"+ext), "3.4")
	os.MkdirAll(filepath.Join(dir, "bad"), 0o755)
	os.WriteFile(filepath.Join(dir, "bad", "m.go"), []byte("package main\nimport \"os\"\nfunc main(){os.Exit(3)}\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "bad", "go.mod"), []byte("module bad\ngo 1.24\n"), 0o644)
	bc := exec.Command("go", "build", "-o", filepath.Join(dir, "vb"+ext), ".")
	bc.Dir = filepath.Join(dir, "bad")
	if o, err := bc.CombinedOutput(); err != nil {
		t.Fatal(string(o))
	}
	bad, _ := os.ReadFile(filepath.Join(dir, "vb"+ext))

	for _, c := range []struct {
		name, ver, want, note string
		exe                   []byte
		broken, off, down     bool
	}{
		{name: "nouvelle version installée", ver: "3.4", want: "3.4", exe: v2},
		{name: "déjà à jour", ver: "3.3", want: "3.3", exe: v2},
		{name: "fichier modifié refusé", ver: "3.4", want: "3.3", exe: v2, broken: true, note: "refusé"},
		{name: "version qui ne démarre pas", ver: "3.4", want: "3.3", exe: bad, note: "remise en place"},
		{name: "mises à jour coupées", ver: "3.4", want: "3.3", exe: v2, off: true},
		{name: "hors ligne", ver: "3.4", want: "3.3", exe: v2, down: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			sum := fmt.Sprintf("%x", sha256.Sum256(c.exe))
			body := c.exe
			if c.broken {
				body = append(bytes.Clone(c.exe[:len(c.exe)-1]), c.exe[len(c.exe)-1]^1)
			}
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/latest/download/latest.json":
					json.NewEncoder(w).Encode(map[string]any{"version": c.ver, "sha256": sum, "size": len(c.exe), "notes": "essai"})
				case "/download/v" + c.ver + "/Faisceau.exe":
					w.Write(body)
				default:
					http.NotFound(w, r)
				}
			}))
			url := s.URL
			if c.down {
				s.Close()
			} else {
				defer s.Close()
			}
			home := t.TempDir()
			app := filepath.Join(home, "Mes applis", "Faisceau"+ext)
			os.MkdirAll(filepath.Dir(app), 0o755)
			os.WriteFile(app, v1, 0o755)
			env := append(os.Environ(), "FAISCEAU_MAJ="+url, "FAISCEAU_DORT=9s", "HOME="+home, "USERPROFILE="+home, "LOCALAPPDATA="+home, "XDG_CACHE_HOME="+home)
			if c.off {
				os.MkdirAll(filepath.Join(home, "Faisceau"), 0o755)
				os.WriteFile(filepath.Join(home, "Faisceau", "lanceur.json"), []byte(`{"noUpdate":true}`), 0o644)
			}
			p := exec.Command(app)
			p.Env = env
			if err := p.Start(); err != nil {
				t.Fatal(err)
			}
			go p.Wait()
			got := ""
			for end := time.Now().Add(8 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
				if _, m := ask("version"); m != nil {
					if v, _ := m["v"].(string); v != "" {
						got = v
						break
					}
				}
			}
			if got != c.want {
				t.Errorf("version %q en service, %q attendue", got, c.want)
			}
			_, cfg := ask("config")
			if n := fmt.Sprint(cfg["note"]); !strings.Contains(n, c.note) || (c.note == "" && n != "") {
				t.Errorf("note %q", n)
			}
			disk, _ := os.ReadFile(app)
			if want := map[string][]byte{"3.3": v1, "3.4": v2}[c.want]; !bytes.Equal(disk, want) {
				t.Error("le programme sur le disque n'est pas la bonne version")
			}
			// la fenêtre se ferme : le programme doit s'arrêter et libérer le port
			for end := time.Now().Add(20 * time.Second); ; time.Sleep(200 * time.Millisecond) {
				if l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port)); err == nil {
					l.Close()
					break
				}
				if time.Now().After(end) {
					t.Fatal("le programme ne s'arrête pas avec sa fenêtre")
				}
			}
			time.Sleep(500 * time.Millisecond)
		})
	}
}

// Edge rend parfois la main tout de suite : le programme doit rester en service tant que la page lui parle.
func TestFenetreRendueTropTot(t *testing.T) {
	dir := t.TempDir()
	app := filepath.Join(dir, "Faisceau")
	if runtime.GOOS == "windows" {
		app += ".exe"
	}
	build(t, dir, app, "3.3")
	p := exec.Command(app)
	p.Env = append(os.Environ(), "FAISCEAU_MAJ=http://127.0.0.1:1", "FAISCEAU_DORT=1ms", "HOME="+dir, "USERPROFILE="+dir, "LOCALAPPDATA="+dir, "XDG_CACHE_HOME="+dir)
	if err := p.Start(); err != nil {
		t.Fatal(err)
	}
	gone := make(chan struct{})
	go func() { p.Wait(); close(gone) }()
	time.Sleep(1500 * time.Millisecond)
	for i := 0; i < 16; i++ {
		if c, _ := ask("version"); c != 200 {
			t.Fatalf("serveur arrêté après %d échanges alors que la page est ouverte", i)
		}
		time.Sleep(500 * time.Millisecond)
	}
	select {
	case <-gone:
	case <-time.After(10 * time.Second):
		p.Process.Kill()
		t.Fatal("le programme ne s'arrête pas une fois la page fermée")
	}
}

// Mise à jour demandée depuis « À propos », Faisceau étant ouvert.
func TestMiseAJourDepuisLaPage(t *testing.T) {
	dir := t.TempDir()
	app := filepath.Join(dir, "Faisceau")
	if runtime.GOOS == "windows" {
		app += ".exe"
	}
	v2 := build(t, dir, app+".v2", "3.4")
	build(t, dir, app, "3.3")
	ready := false
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "latest.json") {
			v := "3.3"
			if ready {
				v = "3.4"
			}
			json.NewEncoder(w).Encode(map[string]any{"version": v, "sha256": fmt.Sprintf("%x", sha256.Sum256(v2)), "size": len(v2)})
			return
		}
		w.Write(v2)
	}))
	defer s.Close()
	p := exec.Command(app)
	p.Env = append(os.Environ(), "FAISCEAU_MAJ="+s.URL, "FAISCEAU_DORT=12s", "HOME="+dir, "USERPROFILE="+dir, "LOCALAPPDATA="+dir, "XDG_CACHE_HOME="+dir)
	if err := p.Start(); err != nil {
		t.Fatal(err)
	}
	go p.Wait()
	wait := func(v string) bool {
		for end := time.Now().Add(9 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
			if _, m := ask("version"); m["v"] == v {
				return true
			}
		}
		return false
	}
	if !wait("3.3") {
		t.Fatal("la 3.3 n'est pas en service")
	}
	if _, m := ask("update"); m == nil || m["v"] != nil {
		t.Fatalf("aucune mise à jour attendue : %v", m)
	}
	ready = true
	if _, m := ask("check"); m["v"] != "3.4" {
		t.Fatalf("3.4 attendue à la vérification : %v", m)
	}
	busyOn := func(on bool) {
		r, _ := http.NewRequest("POST", fmt.Sprintf("http://127.0.0.1:%d/api/busy", port), strings.NewReader(fmt.Sprintf(`{"on":%t}`, on)))
		r.Header.Set("X-Faisceau", "1")
		if res, err := (&http.Client{Timeout: time.Second, Transport: &http.Transport{}}).Do(r); err == nil {
			res.Body.Close()
		}
	}
	busyOn(true)
	if _, m := ask("update"); m["v"] != nil || m["err"] == nil {
		t.Fatalf("mise à jour refusée pendant un travail : %v", m)
	}
	busyOn(false)
	if _, m := ask("update"); m["v"] != "3.4" {
		t.Fatalf("3.4 attendue : %v", m)
	}
	if !wait("3.4") {
		t.Fatal("la 3.4 n'a pas pris le relais")
	}
	for end := time.Now().Add(30 * time.Second); ; time.Sleep(300 * time.Millisecond) {
		if l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port)); err == nil {
			l.Close()
			break
		}
		if time.Now().After(end) {
			t.Fatal("le programme ne s'arrête pas")
		}
	}
}

func TestVersions(t *testing.T) {
	for _, c := range []struct {
		a, b string
		w    bool
	}{{"3.10", "3.9", true}, {"3.3", "3.3", false}, {"3.3.1", "3.3", true}, {"3.2", "3.3", false}, {"4.0", "3.9.9", true}} {
		if newer(c.a, c.b) != c.w {
			t.Errorf("%s > %s", c.a, c.b)
		}
	}
}
