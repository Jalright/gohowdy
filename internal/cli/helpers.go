package cli

import (
	"fmt"
	"os"
	"strings"
)

func setConfigValue(configPath, name, value string) error {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to read config: %w", err)
	}

	lines := strings.Split(string(data), "\n")
	found := false
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), name+" ") || strings.HasPrefix(strings.TrimSpace(line), name+"=") {
			lines[i] = name + " = " + value
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("could not find a \"%s\" config option to set", name)
	}

	if err := os.WriteFile(configPath, []byte(strings.Join(lines, "\n")), 0644); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

func getEditor() string {
	editor := os.Getenv("EDITOR")
	if editor != "" {
		if _, err := os.Stat(editor); err == nil {
			return editor
		}
	}

	for _, e := range []string{"/usr/bin/nano", "/bin/nano", "/usr/bin/vi", "/bin/vi"} {
		if _, err := os.Stat(e); err == nil {
			return e
		}
	}

	return ""
}
