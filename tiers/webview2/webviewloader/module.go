// Version réduite pour Faisceau : la DLL signée de Microsoft est posée sur le disque puis chargée normalement par Windows.
package webviewloader

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	once    sync.Once
	dll     *windows.DLL
	loadErr error
)

func load() (*windows.DLL, error) {
	once.Do(func() {
		dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "Faisceau")
		p := filepath.Join(dir, "WebView2Loader.dll")
		if b, err := os.ReadFile(p); err != nil || !bytes.Equal(b, WebView2Loader) {
			os.MkdirAll(dir, 0o755)
			if loadErr = os.WriteFile(p, WebView2Loader, 0o644); loadErr != nil {
				return
			}
		}
		dll, loadErr = windows.LoadDLL(p)
	})
	return dll, loadErr
}

// GetInstalledVersion renvoie la version de WebView2 installée, ou une erreur s'il est absent.
func GetInstalledVersion() (string, error) {
	d, err := load()
	if err != nil {
		return "", err
	}
	p, err := d.FindProc("GetAvailableCoreWebView2BrowserVersionString")
	if err != nil {
		return "", err
	}
	var s *uint16
	if r, _, _ := p.Call(0, uintptr(unsafe.Pointer(&s))); r != 0 || s == nil {
		return "", errors.New("WebView2 absent")
	}
	v := windows.UTF16PtrToString(s)
	windows.CoTaskMemFree(unsafe.Pointer(s))
	return v, nil
}

func CreateCoreWebView2EnvironmentWithOptions(browserExecutableFolder, userDataFolder *uint16, environmentOptions uintptr, environmentCompletedHandle uintptr) (uintptr, error) {
	d, err := load()
	if err != nil {
		return 0, err
	}
	p, err := d.FindProc("CreateCoreWebView2EnvironmentWithOptions")
	if err != nil {
		return 0, err
	}
	r, _, _ := p.Call(uintptr(unsafe.Pointer(browserExecutableFolder)), uintptr(unsafe.Pointer(userDataFolder)), environmentOptions, environmentCompletedHandle)
	return r, nil
}
