package main

import (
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
		if !filepath.IsAbs(dir) || strings.HasPrefix(dir, "\\\\") {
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
