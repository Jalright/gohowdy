package snapshot

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"time"

	"gocv.io/x/gocv"
)

func snapDir() string {
	if d := os.Getenv("GOHOWDY_LOG_DIR"); d != "" {
		return d
	}
	return "/var/log/gohowdy"
}

func Save(frame *gocv.Mat, username string, exitCode int) error {
	if err := os.MkdirAll(snapDir(), 0700); err != nil {
		return fmt.Errorf("cannot create snapshot dir: %w", err)
	}

	timestamp := time.Now().UnixMicro()
	filename := fmt.Sprintf("%s_%d_%d.jpg", username, exitCode, timestamp)
	path := filepath.Join(snapDir(), filename)

	if ok := gocv.IMWrite(path, *frame); !ok {
		return fmt.Errorf("failed to write snapshot: %s", path)
	}
	return nil
}

func Path() string {
	return snapDir()
}

func Generate(frames []gocv.Mat, textLines []string) (string, error) {
	if err := os.MkdirAll(snapDir(), 0700); err != nil {
		return "", fmt.Errorf("cannot create snapshot dir: %w", err)
	}

	outDir := filepath.Join(snapDir(), time.Now().Format("2006-01-02"))
	if err := os.MkdirAll(outDir, 0700); err != nil {
		return "", fmt.Errorf("cannot create daily dir: %w", err)
	}

	timestamp := time.Now().Unix()
	filename := fmt.Sprintf("snapshot-%d.jpg", timestamp)
	outPath := filepath.Join(outDir, filename)

	var result gocv.Mat
	defer result.Close()

	if len(frames) == 1 {
		result = frames[0].Clone()
	} else {
		rows := (len(frames) + 1) / 2
		w := frames[0].Cols()

		maxH := 0
		for _, f := range frames {
			if f.Rows() > maxH {
				maxH = f.Rows()
			}
		}
		h := maxH

		result = gocv.NewMatWithSize(h*rows, w*2, frames[0].Type())
		for i, f := range frames {
			r := i / 2
			c := i % 2
			roi := result.Region(image.Rect(c*w, r*h, (c+1)*w, (r+1)*h))
			f.CopyTo(&roi)
			roi.Close()
		}
	}

	y := 20
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	black := color.RGBA{R: 0, G: 0, B: 0, A: 200}

	for _, line := range textLines {
		sz := gocv.GetTextSize(line, gocv.FontHersheyPlain, 1.2, 1)
		gocv.Rectangle(&result, image.Rect(5, y-sz.Y-4, 10+sz.X, y+4), black, int(gocv.Filled))
		gocv.PutText(&result, line, image.Pt(10, y), gocv.FontHersheyPlain, 1.2, white, 1)
		y += sz.Y + 10
	}

	if ok := gocv.IMWrite(outPath, result); !ok {
		return "", fmt.Errorf("failed to write snapshot: %s", outPath)
	}

	return outPath, nil
}
