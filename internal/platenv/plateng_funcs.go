package platenv

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"uuid"

	"github.com/Simple-Hosting-Stack/ssbdt/internal/buildflags"
)

func FileExists(path string) bool {
	_, err := os.Stat(path)
	if err == nil {
		return true // true for regular files; use `return true, nil` if directories count
	}
	if errors.Is(err, os.ErrNotExist) {
		return false
	}
	// All other errors, such as permission errors, invalid paths, etc. are treated as file not existing
	return false
}

func GetToolPath(tool string) string {
	path, errFindingTool := exec.LookPath(tool)
	if errFindingTool != nil {
		slog.Error("Error finding tool", "tool", tool, "error", errFindingTool)
		return ""
	}

	slog.Info("Found tool", "tool", tool, "path", path)
	return path

}

func StringSliceToFile(path string, lines []string) error {
	// Join lines with "\n" (or "\r\n" on Windows if needed)
	content := strings.Join(lines, "\n")

	// Append a trailing newline (standard POSIX convention)
	if len(lines) > 0 {
		content += "\n"
	}

	return os.WriteFile(path, []byte(content), 0644)
}

func ExecuteShellCommand(command string, params ...string) error {
	slog.Info("Executing command", "command", command, "params", params)
	if buildflags.IsLocalDev {
		slog.Info("Skipping command execution in local development mode")
		return nil
	}
	cmd := exec.Command(command, params...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	errExecutingCommand := cmd.Run()
	if errExecutingCommand != nil {
		slog.Error("Error executing command", "command", command, "params", params, "error", errExecutingCommand)
		return errExecutingCommand
	}

	return nil
}
func ExecuteRemoteCommandAndCaptureOutput(remote, command string, params ...string) (string, error) {
	if buildflags.IsLocalDev {
		slog.Info("Skipping command execution in local development mode")
		return "", nil
	}
	execCommand := []string{
		remote,
		command,
	}
	cmd := exec.Command(GetToolPath("ssh"), append(execCommand, params...)...)
	output, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
			err = fmt.Errorf("%w: %s", err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		slog.Error("Error executing command", "command", command, "params", params, "error", err)
		return "", err
	}

	return strings.TrimSpace(string(output)), nil
}

func ExecuteRemoteCommand(remote, command string, params ...string) error {
	args := []string{
		remote,
		command,
	}
	args = append(args, params...)
	return ExecuteShellCommand(GetToolPath("ssh"), args...)
}

func GetRandomString() string {
	return strings.ReplaceAll(uuid.NewV7().String(), "-", "")
}

func GetTemporaryFileName(filePrefix, ext string) string {
	tempDir := os.TempDir()
	return filepath.Join(tempDir, filePrefix+"-"+GetRandomString()+"."+ext)

}

func EnsureSlashAtEnd(path string) string {
	if !strings.HasSuffix(path, "/") {
		return path + "/"
	}
	return path
}
