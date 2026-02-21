package workers

import (
	"encoding/json"
	"os"
)

const settingsFile = "var/workers/settings.json"

// WorkerStatus returns the worker status (true = enabled, false = disabled)
// If the worker is not found in settings, returns false (disabled by default)
func WorkerStatus(name string) bool {
	data, err := os.ReadFile(settingsFile)
	if err != nil {
		return false
	}

	var settings map[string]bool
	if err := json.Unmarshal(data, &settings); err != nil {
		return false
	}

	return settings[name]
}

// WorkerToggle sets the worker status
func WorkerToggle(name string, enabled bool) error {
	var settings map[string]bool

	data, err := os.ReadFile(settingsFile)
	if err == nil {
		json.Unmarshal(data, &settings)
	}

	if settings == nil {
		settings = make(map[string]bool)
	}

	settings[name] = enabled

	jsonData, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}

	// Create directory if it doesn't exist
	if err := os.MkdirAll("var/workers", 0755); err != nil {
		return err
	}

	return os.WriteFile(settingsFile, jsonData, 0644)
}
