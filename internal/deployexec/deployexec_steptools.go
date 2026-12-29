package deployexec

import "log/slog"

func CreateRemoteFolder(remoteFolderName string, server string) error {
	slog.Info("Creating remote folder: ", "remoteFolder", remoteFolderName)
	folder, err := EnsureRemoteFolder(server, remoteFolderName)
	if err != nil {
		return err
	}
	slog.Info("Remote folder created: ", "remoteFolder", folder)
	return nil
}
