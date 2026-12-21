package tui

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// addBrowseRow represents one row in the add-path file browser.
type addBrowseRow struct {
	Display  string
	Path     string
	Dir      string
	IsDir    bool
	IsParent bool
}

// isAddBrowseArchive reports whether name has a supported pack archive extension.
func isAddBrowseArchive(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mcaddon", ".mcpack", ".zip":
		return true
	}
	return false
}

func expandAddBrowseTilde(input string) string {
	if !strings.HasPrefix(input, "~") {
		return input
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return input
	}
	return filepath.Join(home, strings.TrimPrefix(input, "~"))
}

func currentAddBrowseDir() string {
	if wd, err := os.Getwd(); err == nil && wd != "" {
		return wd
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return home
	}
	return "."
}

func withTrailingSeparator(path string) string {
	sep := string(os.PathSeparator)
	if strings.HasSuffix(path, sep) {
		return path
	}
	if os.PathSeparator == '\\' && strings.HasSuffix(path, "/") {
		return path
	}
	return path + sep
}

// resolveAddBrowseTarget derives the directory to list and the filename prefix
// filter from the current input value.
func resolveAddBrowseTarget(input string) (dir, prefix string) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return currentAddBrowseDir(), ""
	}

	expanded := expandAddBrowseTilde(trimmed)
	if info, err := os.Stat(expanded); err == nil && info.IsDir() {
		return filepath.Clean(expanded), ""
	}
	if strings.HasSuffix(expanded, string(os.PathSeparator)) {
		return filepath.Clean(expanded), ""
	}
	return filepath.Dir(expanded), filepath.Base(expanded)
}

func lessAddBrowseName(a, b string) bool {
	lowerA := strings.ToLower(a)
	lowerB := strings.ToLower(b)
	if lowerA != lowerB {
		return lowerA < lowerB
	}
	return a < b
}

// loadAddBrowseRows lists parent, directories, and pack archives in dir.
// Symbolic links are resolved to classify their targets.
func loadAddBrowseRows(dir, prefix string) ([]addBrowseRow, error) {
	var rows []addBrowseRow

	parent := filepath.Clean(filepath.Join(dir, ".."))
	if parent != dir {
		rows = append(rows, addBrowseRow{
			Display:  ".." + string(os.PathSeparator),
			Path:     withTrailingSeparator(parent),
			Dir:      parent,
			IsDir:    true,
			IsParent: true,
		})
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return rows, err
	}

	lowerPrefix := strings.ToLower(prefix)
	var dirs []addBrowseRow
	var files []addBrowseRow

	for _, entry := range entries {
		name := entry.Name()
		if lowerPrefix != "" && !strings.HasPrefix(strings.ToLower(name), lowerPrefix) {
			continue
		}

		full := filepath.Join(dir, name)
		isDir := entry.IsDir()

		if !isDir && entry.Type()&os.ModeSymlink != 0 {
			info, statErr := os.Stat(full)
			if statErr != nil {
				continue
			}
			isDir = info.IsDir()
			if !isDir && !info.Mode().IsRegular() {
				continue
			}
		} else if !isDir && !entry.Type().IsRegular() {
			continue
		}

		if isDir {
			dirs = append(dirs, addBrowseRow{
				Display: name + string(os.PathSeparator),
				Path:    withTrailingSeparator(full),
				Dir:     full,
				IsDir:   true,
			})
			continue
		}

		if !isAddBrowseArchive(name) {
			continue
		}
		files = append(files, addBrowseRow{
			Display: name,
			Path:    full,
		})
	}

	sort.Slice(dirs, func(i, j int) bool {
		return lessAddBrowseName(dirs[i].Display, dirs[j].Display)
	})
	sort.Slice(files, func(i, j int) bool {
		return lessAddBrowseName(files[i].Display, files[j].Display)
	})

	rows = append(rows, dirs...)
	rows = append(rows, files...)
	return rows, nil
}
