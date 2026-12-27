package main

import (
	"errors"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"golang.org/x/sys/windows/svc"
	"os"
	"path/filepath"
	"unsafe"
)

func freeBytes(dir string) (uint64, error) {
	p, e := windows.UTF16PtrFromString(dir)
	if e != nil {
		return 0, e
	}
	var n uint64
	e = windows.GetDiskFreeSpaceEx(p, &n, nil, nil)
	return n, e
}
func protect(b []byte, encrypt bool) ([]byte, error) {
	if len(b) == 0 {
		return nil, errBad
	}
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	var e error
	if encrypt {
		e = windows.CryptProtectData(&in, nil, nil, 0, nil, 1, &out)
	} else {
		e = windows.CryptUnprotectData(&in, nil, nil, 0, nil, 1, &out)
	}
	if e != nil {
		return nil, e
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return append([]byte{}, unsafe.Slice(out.Data, out.Size)...), nil
}

type serviceHandler struct{}

func (serviceHandler) Execute(args []string, req <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending}
	ready := make(chan bool, 1)
	go func() { runApp(filepath.Join(os.Getenv("ProgramData"), "SundService"), ready); ready <- false }()
	if !<-ready {
		return true, 1
	}
	state := svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	status <- state
	for {
		select {
		case <-ready:
			return true, 2
		case r := <-req:
			switch r.Cmd {
			case svc.Interrogate:
				status <- state
			case svc.Stop, svc.Shutdown:
				status <- svc.Status{State: svc.StopPending, WaitHint: 30000}
				finish()
				return false, 0
			}
		}
	}
}
func serviceStart() {
	if e := svc.Run("Sund", serviceHandler{}); e != nil {
		panic(e)
	}
}

func reportOpenError(err error) {
	body, _ := windows.UTF16PtrFromString(err.Error())
	title, _ := windows.UTF16PtrFromString("Sund")
	windows.MessageBox(0, body, title, windows.MB_OK|windows.MB_ICONERROR)
}

// Register only a per-user Open With candidate. Windows owns the default.
func registerOpen(remove bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	const prog = "Sund.Torrent"
	const root = `Software\Classes\`
	const list = root + `.torrent\OpenWithProgids`
	const app = root + prog
	if remove {
		k, e := registry.OpenKey(registry.CURRENT_USER, list, registry.SET_VALUE)
		if e == nil {
			e = k.DeleteValue(prog)
			k.Close()
		}
		if e != nil && !errors.Is(e, registry.ErrNotExist) {
			return e
		}
		for _, path := range []string{app + `\shell\open\command`, app + `\shell\open`, app + `\shell`, app} {
			if e = registry.DeleteKey(registry.CURRENT_USER, path); e != nil && !errors.Is(e, registry.ErrNotExist) {
				return e
			}
		}
	} else {
		for _, item := range [][3]string{{app, "", "Sund Torrent"}, {app + `\shell\open\command`, "", `"` + exe + `" "%1"`}, {list, prog, ""}} {
			k, _, e := registry.CreateKey(registry.CURRENT_USER, item[0], registry.SET_VALUE)
			if e != nil {
				return e
			}
			e = k.SetStringValue(item[1], item[2])
			k.Close()
			if e != nil {
				return e
			}
		}
	}
	windows.NewLazySystemDLL("shell32.dll").NewProc("SHChangeNotify").Call(0x08000000, 0, 0, 0)
	return nil
}
