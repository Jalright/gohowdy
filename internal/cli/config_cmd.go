package cli

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/jalright/gohowdy/internal/paths"
)

func Config() {
	configPath := paths.ConfigFilePath()
	editor := getEditor()

	if editor == "" {
		fmt.Println("Error: Could not find a suitable text editor.")
		fmt.Println("Please install 'nano' or 'vi', or set the EDITOR environment variable.")
		os.Exit(1)
	}

	editorName := editor
	if idx := strings.LastIndex(editor, "/"); idx >= 0 {
		editorName = editor[idx+1:]
	}

	fmt.Printf("Opening config.ini in %s\n", editorName)

	cmd := exec.Command(editor, configPath)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open editor: %v\n", err)
		os.Exit(1)
	}
}
