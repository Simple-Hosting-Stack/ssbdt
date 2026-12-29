package deployexec

import (
	"fmt"
	"log/slog"

	"github.com/Simple-Hosting-Stack/ssbdt/internal/deployconfig"
)

// ExecuteDeployment runs each deployment step in order and stops at the first failure.
func ExecuteDeployment(config *deployconfig.DeployConfig, envName string) error {
	slog.Info("Executing deployment", "app", config.Config.AppName)

	steps := []struct {
		name string
		run  func() error
	}{
		{"build tasks", func() error { return ExecuteBuildTasks(config) }},
		{"publish tasks", func() error { return ExecutePublishTasks(config) }},
		{"local scripts", func() error { return ExecuteLocalScripts(config) }},
		{"copy to server", func() error { return ExecuteCopyToServer(config, envName) }},
		{"server scripts", func() error { return ExecuteRemoteScripts(config, envName) }},
	}
	for _, step := range steps {
		if err := step.run(); err != nil {
			return fmt.Errorf("%s: %w", step.name, err)
		}
	}
	return nil
}
