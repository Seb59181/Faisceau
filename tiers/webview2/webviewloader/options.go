// Ajout de Faisceau : options d'environnement WebView2 (arguments du moteur). La variable d'environnement prévue pour cela
// est ignorée par les moteurs récents, il faut donc fournir l'objet COM ICoreWebView2EnvironmentOptions.
package webviewloader

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

type optionsVtbl struct {
	queryInterface, addRef, release                                                              uintptr
	getArgs, putArgs, getLanguage, putLanguage, getTarget, putTarget, getSingleSignOn, putSingle uintptr
}

type options struct{ vtbl *optionsVtbl }

const (
	ok            = 0
	noInterface   = 0x80004002
	nullPointer   = 0x80004003
	outOfMemory   = 0x8007000E
	targetVersion = "100.0.1185.36"
)

var (
	iidUnknown  = windows.GUID{Data1: 0x00000000, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidOptions  = windows.GUID{Data1: 0x2FDE08A8, Data2: 0x1E9A, Data3: 0x4766, Data4: [8]byte{0x8C, 0x05, 0x95, 0xA9, 0xCE, 0xB9, 0xD1, 0xC5}}
	coTaskAlloc = windows.NewLazySystemDLL("ole32.dll").NewProc("CoTaskMemAlloc")

	browserArgs string
	theOptions  *options // unique, gardé en vie par cette variable
)

func giveString(s string, out **uint16) uintptr {
	if out == nil {
		return nullPointer
	}
	u, err := windows.UTF16FromString(s)
	if err != nil {
		return outOfMemory
	}
	p, _, _ := coTaskAlloc.Call(uintptr(len(u) * 2))
	if p == 0 {
		return outOfMemory
	}
	copy(unsafe.Slice((*uint16)(*(*unsafe.Pointer)(unsafe.Pointer(&p))), len(u)), u)
	*out = (*uint16)(*(*unsafe.Pointer)(unsafe.Pointer(&p)))
	return ok
}

// EnvironmentOptions renvoie l'objet COM portant les arguments du moteur.
func EnvironmentOptions(args string) uintptr {
	browserArgs = args
	if theOptions == nil {
		one := windows.NewCallback(func(this uintptr) uintptr { return 1 })
		put := windows.NewCallback(func(this, v uintptr) uintptr { return ok })
		theOptions = &options{&optionsVtbl{
			queryInterface: windows.NewCallback(func(this uintptr, iid *windows.GUID, out *uintptr) uintptr {
				if iid == nil || out == nil {
					return nullPointer
				}
				if *iid == iidUnknown || *iid == iidOptions {
					*out = this
					return ok
				}
				*out = 0
				return noInterface
			}),
			addRef: one, release: one,
			getArgs: windows.NewCallback(func(this uintptr, out **uint16) uintptr { return giveString(browserArgs, out) }), putArgs: put,
			getLanguage: windows.NewCallback(func(this uintptr, out **uint16) uintptr { return giveString("", out) }), putLanguage: put,
			getTarget: windows.NewCallback(func(this uintptr, out **uint16) uintptr { return giveString(targetVersion, out) }), putTarget: put,
			getSingleSignOn: windows.NewCallback(func(this uintptr, out *int32) uintptr {
				if out == nil {
					return nullPointer
				}
				*out = 0
				return ok
			}), putSingle: put,
		}}
	}
	return uintptr(unsafe.Pointer(theOptions))
}
