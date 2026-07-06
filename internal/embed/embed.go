package embed

import (
	"crypto/sha256"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

//go:embed pigo/facefinder
var pigoCascade []byte

//go:embed models/nn4.small2.v1.t7
var openFaceModel []byte

func PigoCascade() []byte {
	return pigoCascade
}

func OpenFaceModel() []byte {
	return openFaceModel
}

func extractToCache(name string, data []byte) (string, error) {
	dir := filepath.Join(cacheDir(), "gohowdy-data")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", fmt.Errorf("cannot create cache dir: %w", err)
	}

	hash := sha256.Sum256(data)
	path := filepath.Join(dir, fmt.Sprintf("%s-%x", name, hash[:8]))
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		return "", fmt.Errorf("cannot write cache file: %w", err)
	}
	return path, nil
}

func cacheDir() string {
	if d := os.Getenv("XDG_CACHE_HOME"); d != "" {
		return d
	}
	if d := os.Getenv("HOME"); d != "" {
		return filepath.Join(d, ".cache")
	}
	if runtime.GOOS == "linux" {
		return "/tmp"
	}
	return os.TempDir()
}

func OpenFaceModelPath() string {
	if len(openFaceModel) == 0 {
		panic("OpenFace model not embedded (run 'make data' first)")
	}
	path, err := extractToCache("nn4.small2.v1.t7", openFaceModel)
	if err != nil {
		panic(err)
	}
	return path
}
