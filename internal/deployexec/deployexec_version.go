package deployexec

import (
	"fmt"
	"path"

	"github.com/Simple-Hosting-Stack/ssbdt/internal/deployconfig"
)

// currentLinkName is the symlink in the remote folder that points at the live release.
const currentLinkName = "current"

// activateRelease points the current link at releaseDir, running the preversion
// scripts before and the postversion scripts after. A preversion failure leaves
// the link unchanged; a postversion failure does not move it back.
func activateRelease(config *deployconfig.DeployConfig, server, remoteFolder, releaseDir string) error {
	link := path.Join(remoteFolder, currentLinkName)
	// Lets the scripts refer to the release being deployed and to the link.
	env := "export SSBDT_RELEASE_DIR=" + shellQuote(releaseDir) +
		" SSBDT_CURRENT_LINK=" + shellQuote(link) + "; "

	if err := runRemoteScripts(server, config.PreVersionScript, env); err != nil {
		return fmt.Errorf("preversion: %w", err)
	}
	// The target is relative so it also works when remoteFolder is relative.
	if _, err := EnsureRemoteSymlink(server, path.Base(releaseDir), link); err != nil {
		return err
	}
	if err := runRemoteScripts(server, config.PostVersionScript, env); err != nil {
		return fmt.Errorf("postversion (%s already points at the new release): %w", link, err)
	}
	return nil
}
