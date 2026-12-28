package main

import (
	"syscall"
)

func freeBytes(dir string) (uint64, error) {
	var st syscall.Statfs_t
	e := syscall.Statfs(dir, &st)
	return st.Bavail * uint64(st.Bsize), e
}
func protect(b []byte, encrypt bool) ([]byte, error) { return b, nil }
func serviceStart()                                  { panic("Windows krävs") }
func reportOpenError(err error)                      { println(err.Error()) }
func registerOpen(remove bool) error                 { return errBad }

func startSiteDesktop(string) {}
func siteDesktop(bool)        {}

func engineStart() error        { return nil }
func engineClose(graceful bool) {}
func engineSmoke() error        { return errBad }
