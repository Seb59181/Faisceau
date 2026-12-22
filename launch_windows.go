package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

// openWindow ouvre l'application dans une fenêtre Edge ou Chrome ; nil si aucun des deux n'est installé.
func openWindow(url string) *window_ {
	if fakeWindow != nil {
		return fakeWindow()
	}
	local := os.Getenv("LOCALAPPDATA")
	prof := filepath.Join(local, "Faisceau", "fenetre")
	pf, pf86 := os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")
	cands := []string{
		filepath.Join(pf86, `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(pf, `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(pf, `Google\Chrome\Application\chrome.exe`),
		filepath.Join(pf86, `Google\Chrome\Application\chrome.exe`),
		filepath.Join(local, `Google\Chrome\Application\chrome.exe`),
	}
	for _, c := range cands {
		if _, err := os.Stat(c); err != nil {
			continue
		}
		cmd := exec.Command(c, "--app="+url, "--user-data-dir="+prof, "--window-size=1440,900",
			"--no-first-run", "--no-default-browser-check", "--disable-features=Translate",
			// l'envoi au laser ne doit pas ralentir quand la fenêtre est réduite
			"--disable-background-timer-throttling", "--disable-renderer-backgrounding", "--disable-backgrounding-occluded-windows")
		if err := cmd.Start(); err == nil {
			return &window_{pid: cmd.Process.Pid, wait: func() { cmd.Wait() }}
		}
	}
	alert("Faisceau", "Microsoft Edge ou Google Chrome est introuvable.\nFaisceau s'ouvre dans le navigateur par défaut (le pilotage USB demande Edge ou Chrome).")
	exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	return nil
}

func alert(title, text string) {
	u := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	u.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x40)
}

func openDir(d string) { exec.Command("explorer.exe", d).Start() }

func waitPID(pid int) {
	if p, err := os.FindProcess(pid); err == nil {
		p.Wait()
	}
}
