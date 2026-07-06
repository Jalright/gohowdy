package face

import (
	"fmt"
	"image"
	"os"
	"unsafe"

	"gocv.io/x/gocv"
)

type Encoder struct {
	net gocv.Net
}

func NewEncoder(modelPath string) (*Encoder, error) {
	if _, err := os.Stat(modelPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("model file not found: %s", modelPath)
	}

	net := gocv.ReadNetFromTorch(modelPath)
	if netIsNil(net) {
		return nil, fmt.Errorf("failed to load model (nil net): %s", modelPath)
	}

	return &Encoder{net: net}, nil
}

func (e *Encoder) Encode(frame gocv.Mat, face Face) ([]float64, error) {
	faceRegion := frame.Region(face.Rect)
	if faceRegion.Empty() {
		return nil, fmt.Errorf("empty face region")
	}
	defer faceRegion.Close()

	resized := gocv.NewMat()
	defer resized.Close()

	gocv.Resize(faceRegion, &resized, image.Pt(96, 96), 0, 0, gocv.InterpolationLinear)

	blob := gocv.BlobFromImage(resized, 1.0/255.0, image.Pt(96, 96), gocv.NewScalar(0, 0, 0, 0), false, false)

	e.net.SetInput(blob, "")

	prob := e.net.Forward("")
	defer prob.Close()

	f32Data, err := prob.DataPtrFloat32()
	if err != nil {
		return nil, fmt.Errorf("failed to get encoding data: %w", err)
	}

	data := make([]float64, len(f32Data))
	for i, v := range f32Data {
		data[i] = float64(v)
	}

	if len(data) > 128 {
		data = data[:128]
	}

	return data, nil
}

func (e *Encoder) Close() {
	if !netIsNil(e.net) {
		e.net.Close()
	}
}

type netInternal struct {
	p unsafe.Pointer
}

func netIsNil(net gocv.Net) bool {
	return (*netInternal)(unsafe.Pointer(&net)).p == nil
}
