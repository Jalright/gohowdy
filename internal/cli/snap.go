package cli

import (
	"fmt"
	"os"

	"gocv.io/x/gocv"

	"github.com/jalright/gohowdy/internal/camera"
	"github.com/jalright/gohowdy/internal/config"
	"github.com/jalright/gohowdy/internal/paths"
	"github.com/jalright/gohowdy/internal/snapshot"
)

func Snap() {
	cfg, err := config.Load(paths.ConfigFilePath())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	devicePath := cfg.Video.DevicePath
	if devicePath == "none" {
		fmt.Fprintf(os.Stderr, "Please configure device_path in config first\n")
		os.Exit(1)
	}

	cam, err := camera.NewCapture(devicePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening camera: %v\n", err)
		os.Exit(1)
	}
	defer cam.Release()

	cam.ReadFrame()

	var frames []gocv.Mat
	for len(frames) < 4 {
		frame, _, err := cam.ReadFrame()
		if err != nil {
			continue
		}
		frames = append(frames, frame)
	}

	textLines := []string{
		"GENERATED SNAPSHOT",
		fmt.Sprintf("Dark threshold config: %.1f", cfg.Video.DarkThreshold),
		fmt.Sprintf("Certainty config: %.1f", cfg.Video.Certainty),
	}

	filepath, err := snapshot.Generate(frames, textLines)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating snapshot: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Generated snapshot saved as")
	fmt.Println(filepath)
}
