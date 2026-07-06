package cli

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gocv.io/x/gocv"

	"github.com/jalright/gohowdy/internal/camera"
	"github.com/jalright/gohowdy/internal/config"
	"github.com/jalright/gohowdy/internal/face"
	"github.com/jalright/gohowdy/internal/models"
	"github.com/jalright/gohowdy/internal/paths"
)

var slowMode bool

func Test(user string) {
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

	detector, err := face.NewDetector(paths.PigoCascadePath())
	if err != nil {
		detector, err = face.NewDetector("")
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading face detector: %v\n", err)
		os.Exit(1)
	}

	store := models.NewStore(paths.UserModelsDir())
	modelList, encodings, _ := store.Load(user)

	certaintyThreshold := cfg.CertaintyNormalized()
	darkThreshold := cfg.Video.DarkThreshold
	exposure := cfg.Video.Exposure
	_ = modelList
	_ = certaintyThreshold

	clahe := gocv.NewCLAHEWithParams(2.0, image.Pt(8, 8))
	defer clahe.Close()

	fmt.Println("\nOpening a window with a test feed")
	fmt.Println("Press Ctrl+C in this terminal to quit")
	fmt.Println("Click on the image to enable or disable slow mode\n")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT)

	window := gocv.NewWindow("GoHowdy Test")
	defer window.Close()

	totalFrames := 0
	secFrames := 0
	fps := 0
	lastSec := time.Now().Second()
	mask := gocv.NewMat()
	defer mask.Close()

	green := color.RGBA{R: 0, G: 255, B: 0, A: 255}
	red := color.RGBA{R: 0, G: 0, B: 230, A: 255}
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	yellow := color.RGBA{R: 0, G: 200, B: 0, A: 255}

	for {
		select {
		case <-sigCh:
			fmt.Println("\nClosing window")
			return
		default:
		}

		totalFrames++
		secFrames++

		nowSec := time.Now().Second()
		if nowSec != lastSec {
			fps = secFrames
			secFrames = 0
			lastSec = nowSec
		}

		frame, gsframe, err := cam.ReadFrame()
		if err != nil {
			continue
		}

		clahe.Apply(gsframe, &gsframe)

		overlay := gocv.NewMat()
		gocv.CvtColor(gsframe, &overlay, gocv.ColorGrayToBGR)

		height := gsframe.Rows()
		width := gsframe.Cols()

		hist := gocv.NewMat()
		gocv.CalcHist([]gocv.Mat{gsframe}, []int{0}, mask, &hist, []int{8}, []float64{0, 256}, false)
		if hist.Empty() {
			frame.Close()
			gsframe.Close()
			continue
		}
		histTotal := 0.0
		for i := 0; i < 8; i++ {
			histTotal += hist.GetDoubleAt(i, 0)
		}

		for idx := 0; idx < 8; idx++ {
			valuePerc := 0.0
			if histTotal > 0 {
				valuePerc = hist.GetDoubleAt(idx, 0) / histTotal * 100
			}
			r := image.Rect(20+10*idx, 10, 10+10*idx, int(valuePerc/2+10))
			gocv.Rectangle(&overlay, r, yellow, int(gocv.Filled))
		}

		gocv.PutText(&overlay, fmt.Sprintf("RESOLUTION: %dx%d", height, width), image.Pt(10, height-10), gocv.FontHersheySimplex, 0.3, white, 0)
		gocv.PutText(&overlay, fmt.Sprintf("FPS: %d", fps), image.Pt(10, height-20), gocv.FontHersheySimplex, 0.3, white, 0)
		gocv.PutText(&overlay, fmt.Sprintf("FRAMES: %d", totalFrames), image.Pt(10, height-30), gocv.FontHersheySimplex, 0.3, white, 0)

		if slowMode {
			gocv.PutText(&overlay, "SLOW MODE", image.Pt(width-66, height-10), gocv.FontHersheySimplex, 0.3, color.RGBA{R: 0, G: 0, B: 255, A: 255}, 0)
		}

		if histTotal > 0 {
			darkness := hist.GetDoubleAt(0, 0) / histTotal * 100
			if darkness > darkThreshold {
				gocv.PutText(&overlay, "DARK FRAME", image.Pt(width-68, 16), gocv.FontHersheySimplex, 0.3, red, 0)
			} else {
				gocv.PutText(&overlay, "SCAN FRAME", image.Pt(width-68, 16), gocv.FontHersheySimplex, 0.3, green, 0)

				faces, err := detector.Detect(gsframe)
				if err == nil {
					for _, f := range faces {
						color := red
						x := (f.Rect.Max.X-f.Rect.Min.X)/2 + f.Rect.Min.X
						y := (f.Rect.Max.Y-f.Rect.Min.Y)/2 + f.Rect.Min.Y
						r := (f.Rect.Max.X - f.Rect.Min.X) / 2
						r = int(float64(r) * 1.2)

						if len(encodings) > 0 {
							color = green
						}

						gocv.Circle(&overlay, image.Pt(x, y), r, color, 2)
					}
				}
			}
		}
		hist.Close()

		alpha := 0.65
		dst := gocv.NewMat()
		gocv.AddWeighted(overlay, alpha, frame, 1-alpha, 0, &dst)
		window.IMShow(dst)
		dst.Close()
		overlay.Close()
		frame.Close()
		gsframe.Close()

		if window.WaitKey(1) >= 0 {
			return
		}

		if slowMode {
			gocv.WaitKey(500)
		}

		if exposure >= 0 {
			cam.SetExposure()
		}
	}
}
