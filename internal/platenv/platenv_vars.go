package platenv

import (
	"os"
	"path/filepath"
)

func GetConfigDirectory() string {
	userConfigDir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}

	return filepath.Join(userConfigDir, "ssbdt")
}
