package cli

import (
	"fmt"
	"image"
	"os"
	"time"

	"gocv.io/x/gocv"

	"github.com/jalright/gohowdy/internal/camera"
	"github.com/jalright/gohowdy/internal/config"
	"github.com/jalright/gohowdy/internal/face"
	"github.com/jalright/gohowdy/internal/models"
	"github.com/jalright/gohowdy/internal/paths"
)

func Add(user string, label string, plain bool, skipPrompt bool) {
	cfg, err := config.Load(paths.ConfigFilePath())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	detector, err := face.NewDetector(paths.PigoCascadePath())
	if err != nil {
		detector, err = face.NewDetector("")
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading face detector: %v\n", err)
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

	store := models.NewStore(paths.UserModelsDir())

	modelList, err := loadEncodings(store, user)

	nextID := 0
	if len(modelList) > 0 {
		nextID = modelList[len(modelList)-1].ID + 1
	}

	if label == "" {
		label = fmt.Sprintf("Model #%d", nextID)
	}

	if !skipPrompt && !plain {
		fmt.Printf("Adding face model for the user %s\n", user)
	}

	insertModel := models.FaceModel{
		Time:  time.Now().Unix(),
		Label: label,
		ID:    nextID,
	}

	fmt.Println("\nPlease look straight into the camera")
	time.Sleep(2 * time.Second)

	clahe := gocv.NewCLAHEWithParams(2.0, image.Pt(8, 8))
	defer clahe.Close()

	darkThreshold := cfg.Video.DarkThreshold
	mask := gocv.NewMat()
	defer mask.Close()

	var foundFace *face.Face
	for frames := 0; frames < 60; frames++ {
		frame, gsframe, err := cam.ReadFrame()
		if err != nil {
			continue
		}

		clahe.Apply(gsframe, &gsframe)

		hist := gocv.NewMat()
		gocv.CalcHist([]gocv.Mat{gsframe}, []int{0}, mask, &hist, []int{8}, []float64{0, 256}, false)
		if !hist.Empty() {
			histTotal := 0.0
			for i := 0; i < 8; i++ {
				histTotal += hist.GetDoubleAt(i, 0)
			}

			if histTotal > 0 {
				darkness := hist.GetDoubleAt(0, 0) / histTotal * 100
				if darkness > darkThreshold {
					frame.Close()
					gsframe.Close()
					hist.Close()
					continue
				}
			}
		}
		hist.Close()

		faces, err := detector.Detect(gsframe)
		if err == nil && len(faces) > 0 {
			if len(faces) > 1 {
				frame.Close()
				gsframe.Close()
				continue
			}
			foundFace = &faces[0]
			frame.Close()
			gsframe.Close()
			break
		}

		frame.Close()
		gsframe.Close()
	}

	if foundFace == nil {
		fmt.Println("No face detected, aborting")
		os.Exit(1)
	}

	frame, gsframe, err := cam.ReadFrame()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to read frame: %v\n", err)
		os.Exit(1)
	}
	defer frame.Close()
	defer gsframe.Close()

	encoder, err := face.NewEncoder(paths.OpenFaceModelPath())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading face encoder: %v\n", err)
		os.Exit(1)
	}
	defer encoder.Close()

	encoding, err := encoder.Encode(frame, *foundFace)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error encoding face: %v\n", err)
		os.Exit(1)
	}

	insertModel.Data = [][]float64{encoding}
	modelList = append(modelList, insertModel)

	if err := store.Save(user, modelList); err != nil {
		fmt.Fprintf(os.Stderr, "Error saving model: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nScan complete\nAdded a new model to %s\n", user)
}

func loadEncodings(store *models.Store, user string) ([]models.FaceModel, error) {
	if store.Exists(user) {
		models, _, err := store.Load(user)
		if err != nil {
			return nil, err
		}
		return models, nil
	}
	return nil, nil
}
