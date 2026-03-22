package weather

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "weather-report", "locations.json"), nil
}

func LoadSavedLocations() ([]Location, error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var locs []Location
	if err := json.Unmarshal(data, &locs); err != nil {
		return nil, err
	}
	return locs, nil
}

func IsLocationSaved(loc Location) bool {
	locs, err := LoadSavedLocations()
	if err != nil {
		return false
	}
	for _, existing := range locs {
		if existing.Lat == loc.Lat && existing.Lon == loc.Lon {
			return true
		}
	}
	return false
}

func SaveLocation(loc Location) error {
	locs, err := LoadSavedLocations()
	if err != nil {
		return err
	}

	for _, existing := range locs {
		if existing.Lat == loc.Lat && existing.Lon == loc.Lon {
			return nil // already saved
		}
	}

	locs = append(locs, loc)
	return writeSavedLocations(locs)
}

func RemoveLocation(idx int) error {
	locs, err := LoadSavedLocations()
	if err != nil {
		return err
	}
	if idx < 0 || idx >= len(locs) {
		return nil
	}
	locs = append(locs[:idx], locs[idx+1:]...)
	return writeSavedLocations(locs)
}

func writeSavedLocations(locs []Location) error {
	path, err := configPath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(locs, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
