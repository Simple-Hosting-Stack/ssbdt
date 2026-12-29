package platenv

import (
	"path/filepath"

	"github.com/Simple-Hosting-Stack/ssbdt/internal/buildflags"
	"github.com/Simple-Hosting-Stack/ssbdt/internal/globals"
	"github.com/spf13/cobra"
)

func GetDeployConfigFileName(cmd *cobra.Command) string {
	f, _ := cmd.Flags().GetString("file")
	var file string
	if f == "" {
		file = globals.DefaultDeployFile
	} else {
		file = f
	}
	// Local development builds keep relative files under ./work.
	if !filepath.IsAbs(file) {
		file = filepath.Join(buildflags.LocalDevPathPrefix, file)
	}
	return file
}

func GetDeployConfigFileNameExists(cmd *cobra.Command) string {
	file := GetDeployConfigFileName(cmd)
	if !FileExists(file) {
		return ""
	}
	return file
}
