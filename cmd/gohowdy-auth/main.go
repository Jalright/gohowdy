package main

import (
	"fmt"
	"os"
	"time"

	"github.com/jalright/gohowdy/internal/camera"
	"github.com/jalright/gohowdy/internal/compare"
	"github.com/jalright/gohowdy/internal/config"
	"github.com/jalright/gohowdy/internal/face"
	"github.com/jalright/gohowdy/internal/models"
	"github.com/jalright/gohowdy/internal/paths"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: gohowdy-auth <username>\n")
		os.Exit(compare.ExitAbort)
	}

	user := os.Args[1]

	cfg, err := config.Load(paths.ConfigFilePath())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(compare.ExitAbort)
	}

	store := models.NewStore(paths.UserModelsDir())

	detector, err := face.NewDetector(paths.PigoCascadePath())
	if err != nil {
		detector, err = face.NewDetector("")
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading face detector: %v\n", err)
		os.Exit(compare.ExitAbort)
	}

	devicePath := cfg.Video.DevicePath
	if devicePath == "none" {
		devicePath = "/dev/video0"
	}

	cam, err := camera.NewCapture(devicePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening camera: %v\n", err)
		os.Exit(compare.ExitInvalidDevice)
	}
	defer cam.Release()

	encoder, err := face.NewEncoder(paths.OpenFaceModelPath())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading face encoder: %v\n", err)
		os.Exit(compare.ExitAbort)
	}
	defer encoder.Close()

	engine := compare.NewEngine(cfg, store, detector, encoder, cam, user)

	startTime := time.Now()
	result := engine.Run()

	if cfg.Debug.EndReport {
		fmt.Fprintf(os.Stderr, "Scan result: exit_code=%d certainty=%.4f frames=%d valid=%d dark=%d black=%d time=%.2fs\n",
			result.ExitCode, result.LowestCertainty, result.Frames, result.ValidFrames,
			result.DarkTries, result.BlackTries, time.Since(startTime).Seconds())
	}

	os.Exit(result.ExitCode)
}
