package cli

import (
	"fmt"
	"os"

	"github.com/jalright/gohowdy/internal/paths"
)

func Set(name, value string) {
	configPath := paths.ConfigFilePath()

	if err := setConfigValue(configPath, name, value); err != nil {
		fmt.Fprintf(os.Stderr, "Error setting config: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Config option updated")
}
