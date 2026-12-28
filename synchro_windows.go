package main

import (
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

// localRoots : lecteurs du PC, sans les lecteurs réseau (lents quand ils sont débranchés).
func localRoots() (out []string) {
	n, _ := windows.GetLogicalDrives()
	for i := 2; i < 26; i++ {
		if n&(1<<i) == 0 {
			continue
		}
		r := string(rune('A'+i)) + `:\`
		p, _ := windows.UTF16PtrFromString(r)
		if t := windows.GetDriveType(p); t == windows.DRIVE_FIXED || t == windows.DRIVE_REMOVABLE {
			out = append(out, r)
		}
	}
	return
}

type openFileName struct {
	size                     uint32
	owner, instance          uintptr
	filter, customFilter     *uint16
	maxCustom, filterIndex   uint32
	file                     *uint16
	maxFile                  uint32
	fileTitle                *uint16
	maxFileTitle             uint32
	initialDir, title        *uint16
	flags                    uint32
	fileOffset, extOffset    uint16
	defExt                   *uint16
	custData, hook, template uintptr
	reserved                 uintptr
	dwReserved, flagsEx      uint32
}

// pickFile ouvre la fenêtre « Enregistrer sous » de Windows, au premier plan.
func pickFile(dir, name string) string {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED) == nil {
		defer windows.CoUninitialize()
	}
	u := func(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }
	owner, _, _ := user32.NewProc("CreateWindowExW").Call(0x8|0x80, uintptr(unsafe.Pointer(u("STATIC"))), uintptr(unsafe.Pointer(u("Faisceau"))), 0x80000000, 200, 120, 1, 1, 0, 0, 0, 0) // invisible, toujours devant
	if owner != 0 {
		defer user32.NewProc("DestroyWindow").Call(owner)
		user32.NewProc("SetForegroundWindow").Call(owner)
	}
	buf := make([]uint16, 32768)
	n, _ := windows.UTF16FromString(name)
	copy(buf, n)
	var filter []uint16
	for _, s := range []string{"Réglages Faisceau (*.json)", "*.json"} {
		w, _ := windows.UTF16FromString(s)
		filter = append(filter, w...)
	}
	filter = append(filter, 0)
	o := openFileName{owner: owner, filter: &filter[0], filterIndex: 1, file: &buf[0], maxFile: uint32(len(buf)), initialDir: u(dir), title: u("Fichier de réglages Faisceau"), defExt: u("json"), flags: 0x80000 | 0x800 | 0x8 | 0x4}
	o.size = uint32(unsafe.Sizeof(o))
	if r, _, _ := windows.NewLazySystemDLL("comdlg32.dll").NewProc("GetSaveFileNameW").Call(uintptr(unsafe.Pointer(&o))); r == 0 {
		return ""
	}
	return windows.UTF16ToString(buf)
}

type browseInfo struct {
	owner, root uintptr
	name, title *uint16
	flags       uint32
	fn, param   uintptr
	image       int32
}

func pickFolder(title string) string {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED) == nil {
		defer windows.CoUninitialize()
	}
	u := func(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }
	owner, _, _ := user32.NewProc("CreateWindowExW").Call(0x8|0x80, uintptr(unsafe.Pointer(u("STATIC"))), uintptr(unsafe.Pointer(u("Faisceau"))), 0x80000000, 200, 120, 1, 1, 0, 0, 0, 0)
	if owner != 0 {
		defer user32.NewProc("DestroyWindow").Call(owner)
		user32.NewProc("SetForegroundWindow").Call(owner)
	}
	buf := make([]uint16, 32768)
	bi := browseInfo{owner: owner, name: &buf[0], title: u(title), flags: 0x1 | 0x40} // dossiers réels, fenêtre redimensionnable avec « Nouveau dossier »
	shell := windows.NewLazySystemDLL("shell32.dll")
	id, _, _ := shell.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&bi)))
	if id == 0 {
		return ""
	}
	defer windows.CoTaskMemFree(unsafe.Pointer(id))
	path := make([]uint16, 32768)
	if r, _, _ := shell.NewProc("SHGetPathFromIDListW").Call(id, uintptr(unsafe.Pointer(&path[0]))); r == 0 {
		return ""
	}
	return windows.UTF16ToString(path)
}
