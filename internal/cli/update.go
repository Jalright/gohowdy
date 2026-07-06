package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jalright/gohowdy/internal/embed"
)

func Update() {
	data := embed.OpenFaceModel()
	if len(data) == 0 {
		fmt.Fprintf(os.Stderr, "Error: OpenFace model not embedded in binary\n")
		os.Exit(1)
	}

	dir := "/usr/share/gohowdy"
	path := filepath.Join(dir, "nn4.small2.v1.t7")

	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating directory: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing model file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Model extracted to %s (%d bytes)\n", path, len(data))
}
