package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/jalright/gohowdy/internal/models"
	"github.com/jalright/gohowdy/internal/paths"
)

func Clear(user string, skipPrompt bool) {
	store := models.NewStore(paths.UserModelsDir())

	if !store.Exists(user) {
		fmt.Printf("%s has no models or they have been cleared already\n", user)
		os.Exit(1)
	}

	if !skipPrompt {
		fmt.Printf("This will clear all models for %s\n", user)
		fmt.Print("Do you want to continue [y/N]: ")
		reader := bufio.NewReader(os.Stdin)
		answer, _ := reader.ReadString('\n')
		answer = strings.TrimSpace(strings.ToLower(answer))
		if answer != "y" {
			fmt.Println("\nInterpreting as a \"NO\", aborting")
			os.Exit(1)
		}
	}

	if err := store.Delete(user); err != nil {
		fmt.Fprintf(os.Stderr, "Error clearing models: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\nModels cleared")
}
