package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// returns all *.json files under the given path (file → singleton, dir → non‑recursive)
func LottieFiles(path string) ([]string, error) {
	if IsFile(path) {
		return []string{path}, nil
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".json") {
			continue
		}
		out = append(out, filepath.Join(path, e.Name()))
	}
	return out, nil
}

func MustPrepareOutput(out string, dirMode bool) {
	if dirMode && out == "" {
		out = "optimized"
	}
	if filepath.Ext(out) != "" { // explicit file
		mkdir(filepath.Dir(out))
	} else {
		mkdir(out)
	}
}

func ResolveOutput(src, out string, dirMode bool) (name, dir string) {
	if !dirMode && filepath.Ext(out) == ".json" { // single‑file explicit filename
		return filepath.Base(out), filepath.Dir(out)
	}
	return strings.TrimSuffix(filepath.Base(src), ".json") + "_optimized.json", out
}

func WriteFile(dir, name string, data []byte) error {
	return os.WriteFile(filepath.Join(dir, name), data, 0o644)
}

func IsFile(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && !fi.IsDir()
}

func mkdir(p string) {
	if p == "" {
		return
	}
	if err := os.MkdirAll(p, 0o755); err != nil {
		panic(fmt.Errorf("create dir %s: %w", p, err))
	}
}

func IsDir(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}
