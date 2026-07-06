package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/jalright/gohowdy/internal/models"
	"github.com/jalright/gohowdy/internal/paths"
)

func Remove(user string, id string, skipPrompt bool) {
	store := models.NewStore(paths.UserModelsDir())

	modelsList, _, err := store.Load(user)
	if err != nil {
		fmt.Printf("No face model known for the user %s\n", user)
		os.Exit(1)
	}

	var found *models.FaceModel
	for i, m := range modelsList {
		if fmt.Sprintf("%d", m.ID) == id {
			found = &modelsList[i]
			break
		}
	}

	if found == nil {
		fmt.Printf("No model with ID %s exists for %s\n", id, user)
		os.Exit(1)
	}

	if !skipPrompt {
		fmt.Printf("This will remove the model called \"%s\" for %s\n", found.Label, user)
		fmt.Print("Do you want to continue [y/N]: ")
		reader := bufio.NewReader(os.Stdin)
		answer, _ := reader.ReadString('\n')
		answer = strings.TrimSpace(strings.ToLower(answer))
		if answer != "y" {
			fmt.Println("\nInterpreting as a \"NO\", aborting")
			os.Exit(1)
		}
	}

	if len(modelsList) == 1 {
		store.Delete(user)
		fmt.Println("Removed last model, gohowdy disabled for user")
		return
	}

	var newModels []models.FaceModel
	for _, m := range modelsList {
		if fmt.Sprintf("%d", m.ID) != id {
			newModels = append(newModels, m)
		}
	}

	if err := store.Save(user, newModels); err != nil {
		fmt.Fprintf(os.Stderr, "Error saving models: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Removed model %s\n", id)
}
