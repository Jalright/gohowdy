package face

import (
	"fmt"
	"image"
	"os"

	pigo "github.com/esimov/pigo/core"
	"gocv.io/x/gocv"

	"github.com/jalright/gohowdy/internal/paths"
)

type Face struct {
	Row     int
	Col     int
	Scale   int
	Quality float32
	Rect    image.Rectangle
}

type Detector struct {
	classifier *pigo.Pigo
}

func NewDetector(cascadePath string) (*Detector, error) {
	if cascadePath == "" {
		data := paths.PigoCascadeData()
		return NewDetectorFromData(data)
	}
	if _, err := os.Stat(cascadePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("cascade file not found: %s", cascadePath)
	}

	data, err := os.ReadFile(cascadePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read cascade file: %w", err)
	}
	return NewDetectorFromData(data)
}

func NewDetectorFromData(cascadeData []byte) (*Detector, error) {
	if len(cascadeData) == 0 {
		return nil, fmt.Errorf("empty cascade data")
	}

	p := pigo.NewPigo()
	classifier, err := p.Unpack(cascadeData)
	if err != nil {
		return nil, fmt.Errorf("failed to unpack cascade: %w", err)
	}

	return &Detector{
		classifier: classifier,
	}, nil
}

func (d *Detector) Detect(frame gocv.Mat) ([]Face, error) {
	img, err := frame.ToImage()
	if err != nil {
		return nil, fmt.Errorf("failed to convert frame to image: %w", err)
	}

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	pixels := pigo.RgbToGrayscale(img)

	cParams := pigo.CascadeParams{
		MinSize:     150,
		MaxSize:     1000,
		ShiftFactor: 0.1,
		ScaleFactor: 1.1,
		ImageParams: pigo.ImageParams{
			Pixels: pixels,
			Rows:   height,
			Cols:   width,
			Dim:    width,
		},
	}

	dets := d.classifier.RunCascade(cParams, 1.0)
	dets = d.classifier.ClusterDetections(dets, 0.2)

	var faces []Face
	for _, det := range dets {
		if det.Q <= 0 {
			continue
		}

		// Shrink the bounding box by 15% from each side to focus on
		// the inner face region, reducing background noise for encoding.
		margin := int(float64(det.Scale) * 0.15)
		rect := image.Rect(
			det.Col-det.Scale/2+margin,
			det.Row-det.Scale/2+margin,
			det.Col+det.Scale/2-margin,
			det.Row+det.Scale/2-margin,
		)
		if rect.Dx() <= 0 || rect.Dy() <= 0 {
			continue
		}

		faces = append(faces, Face{
			Row:     det.Row,
			Col:     det.Col,
			Scale:   det.Scale,
			Quality: det.Q,
			Rect:    rect,
		})
	}

	return faces, nil
}
