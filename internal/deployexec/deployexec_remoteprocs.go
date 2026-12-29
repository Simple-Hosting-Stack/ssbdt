package deployexec

import (
	"fmt"
	"strings"

	"github.com/Simple-Hosting-Stack/ssbdt/internal/buildflags"
	"github.com/Simple-Hosting-Stack/ssbdt/internal/platenv"
)

// RemoteFolderExists reports whether folder is a directory on server. A non-nil
// error means the check itself could not be run, for example because SSH failed.
func RemoteFolderExists(server, folder string) (bool, error) {
	// Local development builds never contact the server.
	if buildflags.IsLocalDev {
		return true, nil
	}

	// ssh hands this string to the remote user's shell.
	script := "test -d " + shellQuote(folder) + " && echo Y || echo N"
	output, err := platenv.ExecuteRemoteCommandAndCaptureOutput(server, script)
	if err != nil {
		return false, fmt.Errorf("checking for folder %q on %s: %w", folder, server, err)
	}
	return output == "Y", nil
}

// EnsureRemoteFolder creates folder on server, including any missing parents,
// if it does not already exist, and returns its path.
func EnsureRemoteFolder(server, folder string) (string, error) {
	// Local development builds never contact the server.
	if buildflags.IsLocalDev {
		return folder, nil
	}

	script := "mkdir -p -- " + shellQuote(folder)
	if _, err := platenv.ExecuteRemoteCommandAndCaptureOutput(server, script); err != nil {
		return "", fmt.Errorf("creating folder %q on %s: %w", folder, server, err)
	}
	return folder, nil
}

// EnsureRemoteSymlink creates the symlink link on server pointing to target, or
// repoints it if it already exists, and returns the link path. It refuses to
// touch a link path that holds a regular file or directory. A relative target is
// resolved from the folder containing the link.
func EnsureRemoteSymlink(server, target, link string) (string, error) {
	// Local development builds never contact the server.
	if buildflags.IsLocalDev {
		return link, nil
	}

	if _, err := platenv.ExecuteRemoteCommandAndCaptureOutput(server, symlinkScript(target, link)); err != nil {
		return "", fmt.Errorf("linking %q to %q on %s: %w", link, target, server, err)
	}
	return link, nil
}

// symlinkScript builds the shell script run by EnsureRemoteSymlink.
func symlinkScript(target, link string) string {
	// A trailing slash would make the shell follow the link instead of testing it.
	quotedLink := shellQuote(strings.TrimRight(link, "/"))
	// Without the guard, ln would create the link inside an existing directory.
	// -n replaces a link to a directory rather than following it.
	return "if [ -e " + quotedLink + " ] && [ ! -L " + quotedLink + " ]; then " +
		"echo 'link path exists and is not a symlink' >&2; exit 1; fi; " +
		"ln -sfn -- " + shellQuote(target) + " " + quotedLink
}

// shellQuote wraps s in single quotes so a POSIX shell reads it literally.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
