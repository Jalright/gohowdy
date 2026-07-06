package paths

import (
	"os"
	"path/filepath"

	"github.com/jalright/gohowdy/internal/embed"
)

func configDir() string {
	if d := os.Getenv("GOHOWDY_CONFIG_DIR"); d != "" {
		return d
	}
	if _, err := os.Stat("config/config.ini"); err == nil {
		abs, _ := filepath.Abs("config")
		return abs
	}
	return "/etc/gohowdy"
}

func dataDir() string {
	if d := os.Getenv("GOHOWDY_DATA_DIR"); d != "" {
		return d
	}
	if _, err := os.Stat("data/pigo/facefinder"); err == nil {
		abs, _ := filepath.Abs("data")
		return abs
	}
	return "" // will use embedded data
}

func hasDataDir() bool {
	return dataDir() != ""
}

func ConfigFilePath() string {
	return filepath.Join(configDir(), "config.ini")
}

func UserModelsDir() string {
	if d := os.Getenv("GOHOWDY_MODELS_DIR"); d != "" {
		return d
	}
	return filepath.Join(configDir(), "models")
}

func UserModelPath(user string) string {
	return filepath.Join(UserModelsDir(), user+".dat")
}

func ShapePredictorPath() string {
	d := os.Getenv("GOHOWDY_DLIB_DATA_DIR")
	if d == "" {
		d = "/usr/share/dlib-data"
	}
	return filepath.Join(d, "shape_predictor_5_face_landmarks.dat")
}

func MmodHumanFaceDetectorPath() string {
	d := os.Getenv("GOHOWDY_DLIB_DATA_DIR")
	if d == "" {
		d = "/usr/share/dlib-data"
	}
	return filepath.Join(d, "mmod_human_face_detector.dat")
}

func DlibFaceRecognitionResnetPath() string {
	d := os.Getenv("GOHOWDY_DLIB_DATA_DIR")
	if d == "" {
		d = "/usr/share/dlib-data"
	}
	return filepath.Join(d, "dlib_face_recognition_resnet_model_v1.dat")
}

func SnapshotPath(filename string) string {
	d := os.Getenv("GOHOWDY_LOG_DIR")
	if d == "" {
		d = "/var/log/gohowdy"
	}
	return filepath.Join(d, "snapshots", filename)
}

func LogoPath() string {
	return filepath.Join(dataDir(), "logo.png")
}

func PigoCascadePath() string {
	if d := dataDir(); d != "" {
		return filepath.Join(d, "pigo", "facefinder")
	}
	return ""
}

func OpenFaceModelPath() string {
	if d := dataDir(); d != "" {
		return filepath.Join(d, "models", "nn4.small2.v1.t7")
	}
	sysPath := "/usr/share/gohowdy/nn4.small2.v1.t7"
	if _, err := os.Stat(sysPath); err == nil {
		return sysPath
	}
	return embed.OpenFaceModelPath()
}

func PigoCascadeData() []byte {
	return embed.PigoCascade()
}
