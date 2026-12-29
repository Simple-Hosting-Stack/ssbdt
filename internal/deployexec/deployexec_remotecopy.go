package deployexec

import (
	"log/slog"
	"path/filepath"

	"github.com/Simple-Hosting-Stack/ssbdt/internal/deployconfig"
	"github.com/Simple-Hosting-Stack/ssbdt/internal/platenv"
	"github.com/Simple-Hosting-Stack/ssbdt/internal/utility"
)

func ExecuteCopyToServer(config *deployconfig.DeployConfig, envName string) error {
	var remoteFolderConfigured string
	if keyExists := utility.KeyExistsInMap(config.RemoteConfig, envName); keyExists == false {
		return utility.ErrMissingRequiredEnvironment
	}

	remoteConfig := config.RemoteConfig[envName]
	server := remoteConfig.SSHConnectionName
	srcFolder := platenv.EnsureSlashAtEnd(config.Config.PublishFolder)
	// Check if remote folder is setup for version
	if remoteConfig.IsVersioned {
		remoteFolderConfigured = filepath.Join(remoteConfig.RemoteFolder, utility.GetFormattedTimestamp())
	} else {
		remoteFolderConfigured = remoteConfig.RemoteFolder
	}

	errCreatingRemoteFolder := CreateRemoteFolder(remoteFolderConfigured, server)
	if errCreatingRemoteFolder != nil {
		return errCreatingRemoteFolder
	}

	remoteFolder := server + ":" + platenv.EnsureSlashAtEnd(remoteFolderConfigured)

	slog.Info("Copying publish folder to server", "app", config.Config.AppName)

	if err := platenv.ExecuteShellCommand(platenv.GetToolPath("rsync"), "-avz", srcFolder, remoteFolder); err != nil {
		return err
	}

	if remoteConfig.IsVersioned {
		return activateRelease(config, server, remoteConfig.RemoteFolder, remoteFolderConfigured)
	}
	if len(config.PreVersionScript) > 0 || len(config.PostVersionScript) > 0 {
		slog.Warn("Skipping preversion and postversion scripts, deployment is not versioned", "env", envName)
	}
	return nil
}
