package files

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

func FindFile(fileName string) []string {
	var foundPaths []string
	var roots []string

	if runtime.GOOS == "windows" {
		for _, letter := range "ABCDEFGHIJKLMNOPQRSTUVWXYZ" {
			drive := string(letter) + ":\\"
			if _, err := os.Stat(drive); err == nil {
				roots = append(roots, drive)
			}
		}
	} else {
		roots = []string{"/"}
	}

	for _, root := range roots {
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if !d.IsDir() && d.Name() == fileName {
				foundPaths = append(foundPaths, path)
			}
			return nil
		})
	}
	return foundPaths
}