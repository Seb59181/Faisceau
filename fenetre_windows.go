package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	"github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

var (
	usingNative bool
	moreArgs    string // rempli seulement par les essais
)

func nativeVersion() string {
	v, _ := webviewloader.GetInstalledVersion()
	return v
}

func osVersion() string {
	a, b, c := windows.RtlGetNtVersionNumbers()
	return fmt.Sprintf("Windows %d.%d.%d", a, b, c)
}

var (
	user32      = windows.NewLazySystemDLL("user32.dll")
	setWndProc  = user32.NewProc("SetWindowLongPtrW")
	callWndProc = user32.NewProc("CallWindowProcW")
	msgBox      = user32.NewProc("MessageBoxW")
	oldProc     uintptr
)

// openNative ouvre la fenêtre Faisceau (moteur WebView2 de Windows). nil s'il manque ou refuse de démarrer.
func openNative(url string) *window_ {
	if nativeVersion() == "" {
		return nil
	}
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		AutoFocus:     true,
		DataPath:      filepath.Join(os.Getenv("LOCALAPPDATA"), "Faisceau", "application"),
		BrowserArgs:   "--disable-background-timer-throttling --disable-renderer-backgrounding --disable-backgrounding-occluded-windows --autoplay-policy=no-user-gesture-required" + moreArgs,
		WindowOptions: webview2.WindowOptions{Title: "Faisceau", Width: 1440, Height: 900, Center: true},
	})
	if w == nil {
		return nil
	}
	usingNative = true
	const wmClose, gwlWndProc = 0x10, ^uintptr(3) // -4
	closeNow = func() { user32.NewProc("PostMessageW").Call(uintptr(w.Window()), wmClose, 0, 0) }
	proc := syscall.NewCallback(func(hwnd, m, wp, lp uintptr) uintptr {
		if m == wmClose {
			if busy.Load() {
				t, _ := syscall.UTF16PtrFromString("Faisceau")
				s, _ := syscall.UTF16PtrFromString("Une gravure est en cours.\n\nFermer Faisceau arrête le travail et éteint le laser. Fermer quand même ?")
				if r, _, _ := msgBox.Call(hwnd, uintptr(unsafe.Pointer(s)), uintptr(unsafe.Pointer(t)), 0x4|0x30|0x100); r != 6 {
					return 0
				}
			} else if !closeOK.Load() { // la page enregistre la session et propose d'enregistrer les projets
				closeAck.Store(false)
				w.Eval("window.faisceauFermer?faisceauFermer():fetch('/api/close',{method:'POST',headers:{'X-Faisceau':'1'},body:'{\"step\":\"quit\"}'})")
				go func() {
					time.Sleep(3 * time.Second)
					if !closeAck.Load() { // page bloquée : on ferme quand même
						closeOK.Store(true)
						closeNow()
					}
				}()
				return 0
			}
			laserOff()
		}
		r, _, _ := callWndProc.Call(oldProc, hwnd, m, wp, lp)
		return r
	})
	oldProc, _, _ = setWndProc.Call(uintptr(w.Window()), gwlWndProc, proc)
	w.Navigate(url)
	return &window_{native: true, wait: w.Run}
}

// needWebView explique quoi installer quand le moteur d'affichage de Windows manque.
func needWebView() {
	t, _ := syscall.UTF16PtrFromString("Faisceau")
	s, _ := syscall.UTF16PtrFromString("Faisceau a besoin de « Microsoft Edge WebView2 », un composant gratuit de Windows, pour afficher sa fenêtre.\n\nOuvrir la page de téléchargement de Microsoft ? Installe-le, puis relance Faisceau. Tes projets sont gardés.")
	if r, _, _ := msgBox.Call(0, uintptr(unsafe.Pointer(s)), uintptr(unsafe.Pointer(t)), 0x4|0x40); r == 6 {
		exec.Command("rundll32", "url.dll,FileProtocolHandler", "https://developer.microsoft.com/microsoft-edge/webview2/consumer/").Start()
	}
}

// showExisting ramène devant la fenêtre déjà ouverte.
func showExisting() bool {
	t, _ := syscall.UTF16PtrFromString("Faisceau")
	h, _, _ := user32.NewProc("FindWindowW").Call(0, uintptr(unsafe.Pointer(t)))
	if h == 0 {
		return false
	}
	if r, _, _ := user32.NewProc("IsIconic").Call(h); r != 0 {
		user32.NewProc("ShowWindow").Call(h, 9)
	}
	user32.NewProc("SetForegroundWindow").Call(h)
	return true
}
