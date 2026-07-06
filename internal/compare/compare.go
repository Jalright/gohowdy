package compare

import (
	"image"
	"math"
	"time"

	"gocv.io/x/gocv"

	"github.com/jalright/gohowdy/internal/camera"
	"github.com/jalright/gohowdy/internal/config"
	"github.com/jalright/gohowdy/internal/face"
	"github.com/jalright/gohowdy/internal/models"
	"github.com/jalright/gohowdy/internal/rubberstamp"
)

const (
	ExitSuccess       = 0
	ExitNoFaceModel   = 10
	ExitTimeout       = 11
	ExitAbort         = 12
	ExitTooDark       = 13
	ExitInvalidDevice = 14
	ExitRubberstamp   = 15
)

type Engine struct {
	cfg      *config.Config
	store    *models.Store
	detector *face.Detector
	encoder  *face.Encoder
	cam      *camera.Capture
	user     string
}

func NewEngine(cfg *config.Config, store *models.Store, detector *face.Detector, encoder *face.Encoder, cam *camera.Capture, user string) *Engine {
	return &Engine{
		cfg:      cfg,
		store:    store,
		detector: detector,
		encoder:  encoder,
		cam:      cam,
		user:     user,
	}
}

func L2Distance(a, b []float64) float64 {
	if len(a) != len(b) {
		return math.MaxFloat64
	}
	var sum float64
	for i := range a {
		diff := a[i] - b[i]
		sum += diff * diff
	}
	return math.Sqrt(sum)
}

type ScanResult struct {
	ExitCode        int
	LowestCertainty float64
	Frames          int
	ValidFrames     int
	DarkTries       int
	BlackTries      int
}

func (e *Engine) Run() ScanResult {
	result := ScanResult{LowestCertainty: 10}

	certaintyThreshold := e.cfg.CertaintyNormalized()
	timeout := e.cfg.Video.Timeout
	darkThreshold := e.cfg.Video.DarkThreshold
	maxHeight := e.cfg.Video.MaxHeight
	rotate := e.cfg.Video.Rotate

	_, encodings, err := e.store.Load(e.user)
	if err != nil {
		result.ExitCode = ExitNoFaceModel
		return result
	}

	if len(encodings) == 0 {
		result.ExitCode = ExitNoFaceModel
		return result
	}

	frameStart := time.Now()

	clahe := gocv.NewCLAHEWithParams(2.0, image.Pt(8, 8))
	defer clahe.Close()

	mask := gocv.NewMat()
	defer mask.Close()

	var scalingFactor float64 = 1.0
	scalingApplied := false

	for {
		frame, gsframe, err := e.cam.ReadFrame()
		if err != nil {
			result.ExitCode = ExitInvalidDevice
			return result
		}

		result.Frames++

		if !scalingApplied && maxHeight > 0 && gsframe.Rows() > 0 {
			scalingFactor = maxHeight / float64(gsframe.Rows())
			if scalingFactor < 1.0 {
				scalingApplied = true
			} else {
				scalingFactor = 1.0
				scalingApplied = true
			}
		}

		clahe.Apply(gsframe, &gsframe)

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

		darkness := 0.0
		if histTotal > 0 {
			darkness = hist.GetDoubleAt(0, 0) / histTotal * 100
		}
		hist.Close()

		if histTotal == 0 || darkness == 100 {
			result.BlackTries++
			frame.Close()
			gsframe.Close()
			continue
		}

		result.ValidFrames++

		if darkness > darkThreshold {
			result.DarkTries++
			frame.Close()
			gsframe.Close()
			continue
		}

		if scalingApplied && scalingFactor != 1.0 {
			newW := int(float64(gsframe.Cols()) * scalingFactor)
			newH := int(float64(gsframe.Rows()) * scalingFactor)
			if newW > 0 && newH > 0 {
				gocv.Resize(gsframe, &gsframe, image.Pt(newW, newH), 0, 0, gocv.InterpolationArea)
				gocv.Resize(frame, &frame, image.Pt(newW, newH), 0, 0, gocv.InterpolationArea)
			}
		}

		if rotate == 1 {
			if result.Frames%3 == 1 {
				gocv.Rotate(gsframe, &gsframe, gocv.Rotate90CounterClockwise)
				gocv.Rotate(frame, &frame, gocv.Rotate90CounterClockwise)
			}
			if result.Frames%3 == 2 {
				gocv.Rotate(gsframe, &gsframe, gocv.Rotate90Clockwise)
				gocv.Rotate(frame, &frame, gocv.Rotate90Clockwise)
			}
		} else if rotate == 2 {
			if result.Frames%2 == 0 {
				gocv.Rotate(gsframe, &gsframe, gocv.Rotate90CounterClockwise)
				gocv.Rotate(frame, &frame, gocv.Rotate90CounterClockwise)
			} else {
				gocv.Rotate(gsframe, &gsframe, gocv.Rotate90Clockwise)
				gocv.Rotate(frame, &frame, gocv.Rotate90Clockwise)
			}
		}

		faces, err := e.detector.Detect(gsframe)
		if err == nil && len(faces) > 0 {
			for _, f := range faces {
				encoding, err := e.encoder.Encode(frame, f)
				if err != nil || len(encoding) != 128 {
					continue
				}

				for _, storedEnc := range encodings {
					dist := L2Distance(encoding, storedEnc)
					if dist < result.LowestCertainty {
						result.LowestCertainty = dist
					}

					if dist > 0 && dist < certaintyThreshold {
						rsCfg := &rubberstamp.Config{
							Enabled:    e.cfg.Rubberstamps.Enabled,
							Stamps:     []string{"counter", "timer"},
							ScriptsDir: e.cfg.Rubberstamps.ScriptsDir,
						}
						rsCtx := &rubberstamp.Context{
							Username:    e.user,
							Certainty:   dist,
							FrameCount:  result.ValidFrames,
							AttemptTime: frameStart,
						}
						rsResults := rubberstamp.RunAll(rsCfg, rsCtx)
						for _, r := range rsResults {
							if !r.Passed {
								result.ExitCode = ExitRubberstamp
								return result
							}
						}
						result.ExitCode = ExitSuccess
						return result
					}
				}
			}
		}

		frame.Close()
		gsframe.Close()

		if time.Since(frameStart).Seconds() > float64(timeout) {
			if result.DarkTries == result.ValidFrames {
				result.ExitCode = ExitTooDark
			} else {
				result.ExitCode = ExitTimeout
			}
			return result
		}
	}
}
