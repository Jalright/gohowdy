package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/jalright/gohowdy/internal/config"
	"github.com/jalright/gohowdy/internal/paths"
)

func Disable(argument string) {
	configPath := paths.ConfigFilePath()

	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	var outValue string
	switch strings.ToLower(argument) {
	case "1", "true":
		outValue = "true"
	case "0", "false":
		outValue = "false"
	default:
		fmt.Println("Please only use 0 (enable) or 1 (disable) as an argument")
		os.Exit(1)
	}

	currentDisabled := "false"
	if cfg.Core.Disabled {
		currentDisabled = "true"
	}

	if outValue == currentDisabled {
		fmt.Printf("The disable option has already been set to %s\n", outValue)
		os.Exit(1)
	}

	if err := setConfigValue(configPath, "disabled", outValue); err != nil {
		fmt.Fprintf(os.Stderr, "Error updating config: %v\n", err)
		os.Exit(1)
	}

	if outValue == "true" {
		fmt.Println("GoHowdy has been disabled")
	} else {
		fmt.Println("GoHowdy has been enabled")
	}
}
