package deployexec

import (
	"fmt"
	"log/slog"

	"github.com/Simple-Hosting-Stack/ssbdt/internal/deployconfig"
	"github.com/Simple-Hosting-Stack/ssbdt/internal/platenv"
)

func ExecuteBuildTasks(config *deployconfig.DeployConfig) error {
	return executeTasks(config, "build", config.Config.BuildTasks)
}

func ExecutePublishTasks(config *deployconfig.DeployConfig) error {
	return executeTasks(config, "publish", config.Config.PublishTasks)
}

func executeTasks(config *deployconfig.DeployConfig, taskType string, taskNames []string) error {
	slog.Info("Executing tasks", "app", config.Config.AppName, "type", taskType)
	if len(taskNames) == 0 {
		return nil
	}

	runner, err := config.Config.GetTaskRunner()
	if err != nil {
		// Local scripts can do the work instead of a missing task runner.
		if config.HasLocalScript() {
			slog.Warn("Skipping tasks, relying on local scripts", "type", taskType, "error", err)
			return nil
		}
		return err
	}
	if runner == "" {
		slog.Info("No task runner configured, using only local scripts")
		return nil
	}

	for _, taskName := range taskNames {
		if err := platenv.ExecuteShellCommand(runner, taskName); err != nil {
			return fmt.Errorf("task %q: %w", taskName, err)
		}
	}
	return nil
}
