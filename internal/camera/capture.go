package camera

import (
	"fmt"
	"os"

	"gocv.io/x/gocv"
)

type Capture struct {
	internal   *gocv.VideoCapture
	devicePath string
	frameWidth  int
	frameHeight int
	fps         int
	exposure    int
	forceMJPG   bool
}

func NewCapture(devicePath string, opts ...Option) (*Capture, error) {
	if _, err := os.Stat(devicePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("camera device not found: %s", devicePath)
	}

	c := &Capture{
		devicePath: devicePath,
		frameWidth:  -1,
		frameHeight: -1,
		fps:         0,
		exposure:    -1,
		forceMJPG:   false,
	}

	for _, opt := range opts {
		opt(c)
	}

	vc, err := gocv.OpenVideoCaptureWithAPI(devicePath, gocv.VideoCaptureV4L)
	if err != nil {
		return nil, fmt.Errorf("failed to open camera: %w", err)
	}

	c.internal = vc

	if c.fps > 0 {
		vc.Set(gocv.VideoCaptureFPS, float64(c.fps))
	}

	if c.forceMJPG {
		vc.Set(gocv.VideoCaptureFOURCC, 1196444237)
	}

	if c.frameWidth > 0 {
		vc.Set(gocv.VideoCaptureFrameWidth, float64(c.frameWidth))
	}
	if c.frameHeight > 0 {
		vc.Set(gocv.VideoCaptureFrameHeight, float64(c.frameHeight))
	}

	vc.Grab(1)

	return c, nil
}

type Option func(*Capture)

func WithFrameSize(w, h int) Option {
	return func(c *Capture) {
		c.frameWidth = w
		c.frameHeight = h
	}
}

func WithFPS(fps int) Option {
	return func(c *Capture) {
		c.fps = fps
	}
}

func WithExposure(exposure int) Option {
	return func(c *Capture) {
		c.exposure = exposure
	}
}

func WithForceMJPG(force bool) Option {
	return func(c *Capture) {
		c.forceMJPG = force
	}
}

func (c *Capture) ReadFrame() (gocv.Mat, gocv.Mat, error) {
	frame := gocv.NewMat()

	if !c.internal.Read(&frame) {
		return gocv.Mat{}, gocv.Mat{}, fmt.Errorf("failed to read frame")
	}

	if frame.Empty() {
		return gocv.Mat{}, gocv.Mat{}, fmt.Errorf("empty frame")
	}

	gray := gocv.NewMat()
	gocv.CvtColor(frame, &gray, gocv.ColorBGRToGray)

	return frame, gray, nil
}

func (c *Capture) SetExposure() {
	if c.exposure >= 0 {
		c.internal.Set(gocv.VideoCaptureAutoExposure, 1.0)
		c.internal.Set(gocv.VideoCaptureExposure, float64(c.exposure))
	}
}

func (c *Capture) Release() {
	if c.internal != nil {
		c.internal.Close()
	}
}

func (c *Capture) DevicePath() string {
	return c.devicePath
}
