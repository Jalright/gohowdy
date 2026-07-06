package cli

import (
	"fmt"
	"os"
	"time"

	"github.com/jalright/gohowdy/internal/models"
	"github.com/jalright/gohowdy/internal/paths"
)

func List(user string, plain bool) {
	store := models.NewStore(paths.UserModelsDir())

	models, _, err := store.Load(user)
	if err != nil {
		if !plain {
			fmt.Printf("No face model known for the user %s\n", user)
		}
		os.Exit(1)
	}

	if !plain {
		fmt.Printf("Known face models for %s:\n", user)
		fmt.Println("\nID  Date                 Label")
	}

	for _, m := range models {
		if plain {
			fmt.Printf("%d,%s,%s\n", m.ID, time.Unix(m.Time, 0).Format("2006-01-02 15:04:05"), m.Label)
		} else {
			fmt.Printf("%-4d%s  %s\n", m.ID, time.Unix(m.Time, 0).Format("2006-01-02 15:04:05"), m.Label)
		}
	}
}
