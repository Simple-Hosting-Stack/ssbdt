package deployexec

import (
	"fmt"
	"log/slog"
	"maps"
	"slices"

	"github.com/Simple-Hosting-Stack/ssbdt/internal/deployconfig"
	"github.com/Simple-Hosting-Stack/ssbdt/internal/globals"
	"github.com/Simple-Hosting-Stack/ssbdt/internal/platenv"
)

func ExecuteLocalScripts(ac *deployconfig.DeployConfig) error {
	for _, key := range slices.Sorted(maps.Keys(ac.LocalScript)) {
		script := ac.LocalScript[key]
		scriptFileName := script.ToScript(key)
		slog.Info("Executing local script", "script", scriptFileName)
		if err := platenv.ExecuteShellCommand(globals.ShellInterpreter, scriptFileName); err != nil {
			return fmt.Errorf("script %q: %w", key, err)
		}
	}
	return nil
}

func ExecuteRemoteScripts(ac *deployconfig.DeployConfig, envName string) error {
	return runRemoteScripts(ac.RemoteConfig[envName].SSHConnectionName, ac.ServerScript, "")
}

// runRemoteScripts runs each script's commands on server in script name order,
// stopping at the first failure. prefix is shell code put before every command.
func runRemoteScripts(server string, scripts map[string]deployconfig.ScriptConfig, prefix string) error {
	for _, key := range slices.Sorted(maps.Keys(scripts)) {
		for _, scriptLine := range scripts[key].Commands {
			slog.Info("Executing remote command", "script", scriptLine)
			if err := platenv.ExecuteRemoteCommand(server, prefix+scriptLine); err != nil {
				return fmt.Errorf("script %q, command %q: %w", key, scriptLine, err)
			}
		}
	}
	return nil
}
