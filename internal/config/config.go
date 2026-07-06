package config

import (
	"fmt"
	"os"

	"gopkg.in/gcfg.v1"
)

type Config struct {
	Core struct {
		DetectionNotice  bool   `gcfg:"detection-notice"`
		TimeoutNotice    bool   `gcfg:"timeout-notice"`
		NoConfirmation   bool   `gcfg:"no-confirmation"`
		SuppressUnknown  bool   `gcfg:"suppress-unknown"`
		AbortIfSSH       bool   `gcfg:"abort-if-ssh"`
		AbortIfLidClosed 	bool   `gcfg:"abort-if-lid-closed"`
		Disabled         bool   `gcfg:"disabled"`
		UseCNN           bool   `gcfg:"use-cnn"`
		Workaround       string `gcfg:"workaround"`
	}
	Video struct {
		Certainty        float64 `gcfg:"certainty"`
		Timeout          int     `gcfg:"timeout"`
		DevicePath       string  `gcfg:"device-path"`
		WarnNoDevice     bool    `gcfg:"warn-no-device"`
		MaxHeight        float64 `gcfg:"max-height"`
		FrameWidth       int     `gcfg:"frame-width"`
		FrameHeight      int     `gcfg:"frame-height"`
		DarkThreshold    float64 `gcfg:"dark-threshold"`
		RecordingPlugin  string  `gcfg:"recording-plugin"`
		DeviceFormat     string  `gcfg:"device-format"`
		ForceMJPG        bool    `gcfg:"force-mjpeg"`
		Exposure         int     `gcfg:"exposure"`
		DeviceFPS        int     `gcfg:"device-fps"`
		Rotate           int     `gcfg:"rotate"`
	}
	Snapshots struct {
		SaveFailed     bool `gcfg:"save-failed"`
		SaveSuccessful bool `gcfg:"save-successful"`
	}
	Rubberstamps struct {
		Enabled    bool   `gcfg:"enabled"`
		StampRules string `gcfg:"stamp-rules"`
		ScriptsDir string `gcfg:"scripts-dir"`
	}
	Debug struct {
		EndReport     bool `gcfg:"end-report"`
		VerboseStamps bool `gcfg:"verbose-stamps"`
		GtkStdout     bool `gcfg:"gtk-stdout"`
	}
}

func DefaultConfig() *Config {
	return &Config{
		Core: struct {
			DetectionNotice  bool   `gcfg:"detection-notice"`
			TimeoutNotice    bool   `gcfg:"timeout-notice"`
			NoConfirmation   bool   `gcfg:"no-confirmation"`
			SuppressUnknown  bool   `gcfg:"suppress-unknown"`
			AbortIfSSH       bool   `gcfg:"abort-if-ssh"`
			AbortIfLidClosed 	bool   `gcfg:"abort-if-lid-closed"`
			Disabled         bool   `gcfg:"disabled"`
			UseCNN           bool   `gcfg:"use-cnn"`
			Workaround       string `gcfg:"workaround"`
		}{
			DetectionNotice:  false,
			TimeoutNotice:    true,
			NoConfirmation:   false,
			SuppressUnknown:  false,
			AbortIfSSH:       true,
			AbortIfLidClosed: true,
			Disabled:         false,
			UseCNN:           false,
			Workaround:       "off",
		},
		Video: struct {
			Certainty        float64 `gcfg:"certainty"`
			Timeout          int     `gcfg:"timeout"`
			DevicePath       string  `gcfg:"device-path"`
			WarnNoDevice     bool    `gcfg:"warn-no-device"`
			MaxHeight        float64 `gcfg:"max-height"`
			FrameWidth       int     `gcfg:"frame-width"`
			FrameHeight      int     `gcfg:"frame-height"`
			DarkThreshold    float64 `gcfg:"dark-threshold"`
			RecordingPlugin  string  `gcfg:"recording-plugin"`
			DeviceFormat     string  `gcfg:"device-format"`
			ForceMJPG        bool    `gcfg:"force-mjpeg"`
			Exposure         int     `gcfg:"exposure"`
			DeviceFPS        int     `gcfg:"device-fps"`
			Rotate           int     `gcfg:"rotate"`
		}{
			Certainty:       6.0,
			Timeout:         4,
			DevicePath:      "none",
			WarnNoDevice:    true,
			MaxHeight:       320,
			FrameWidth:      -1,
			FrameHeight:     -1,
			DarkThreshold:   60,
			RecordingPlugin: "opencv",
			DeviceFormat:    "v4l2",
			ForceMJPG:       false,
			Exposure:        -1,
			DeviceFPS:       -1,
			Rotate:          0,
		},
		Snapshots: struct {
			SaveFailed     bool `gcfg:"save-failed"`
			SaveSuccessful bool `gcfg:"save-successful"`
		}{
			SaveFailed:     false,
			SaveSuccessful: false,
		},
		Rubberstamps: struct {
			Enabled    bool   `gcfg:"enabled"`
			StampRules string `gcfg:"stamp-rules"`
			ScriptsDir string `gcfg:"scripts-dir"`
		}{
			Enabled:    false,
			StampRules: "nod\t5s\tfailsafe\tmin_distance=12",
			ScriptsDir: "/lib/security/gohowdy/scripts",
		},
		Debug: struct {
			EndReport     bool `gcfg:"end-report"`
			VerboseStamps bool `gcfg:"verbose-stamps"`
			GtkStdout     bool `gcfg:"gtk-stdout"`
		}{
			EndReport:     false,
			VerboseStamps: false,
			GtkStdout:     false,
		},
	}
}

func Load(configPath string) (*Config, error) {
	cfg := DefaultConfig()

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return cfg, nil
	}

	err := gcfg.ReadFileInto(cfg, configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return cfg, nil
}

func (c *Config) CertaintyNormalized() float64 {
	return c.Video.Certainty / 10.0
}
