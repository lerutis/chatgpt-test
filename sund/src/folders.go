package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

func folders(dir string) (M, error) {
	paths := []string{}
	parent := ""
	if dir == "" {
		if runtime.GOOS == "windows" {
			for c := 'C'; c <= 'Z'; c++ {
				p := string(c) + ":\\"
				if f, e := os.Stat(p); e == nil && f.IsDir() {
					paths = append(paths, p)
				}
			}
		} else {
			paths = append(paths, "/")
		}
	} else {
		if !filepath.IsAbs(dir) || strings.HasPrefix(filepath.ToSlash(dir), "//") || strings.HasPrefix(dir, "\\\\") {
			return nil, errBad
		}
		dir = filepath.Clean(dir)
		parent = filepath.Dir(dir)
		if parent == dir {
			parent = ""
		}
		entries, e := os.ReadDir(dir)
		if e != nil {
			return nil, e
		}
		for _, f := range entries {
			if f.IsDir() && !strings.HasPrefix(f.Name(), ".") {
				paths = append(paths, filepath.Join(dir, f.Name()))
			}
		}
		sort.Strings(paths)
	}
	return M{"Paths": paths, "Parent": parent, "Dir": dir}, nil
}

func requestedDestination(kind, path string) (string, error) {
	if kind != "Annan" {
		return destination(kind)
	}
	path = filepath.Clean(path)
	if !filepath.IsAbs(path) || strings.HasPrefix(filepath.ToSlash(path), "//") || strings.HasPrefix(path, "\\\\") || servicePath(path) {
		return "", errors.New("Välj en fullständig lokal sökväg på servern utanför Windows tjänsteprofil.")
	}
	f, err := os.Stat(path)
	if err != nil || !f.IsDir() {
		return "", errors.New("Mappen finns inte eller är inte åtkomlig på servern.")
	}
	return path, nil
}
