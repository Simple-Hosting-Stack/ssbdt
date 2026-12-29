/*
Copyright © 2026 Daniel Haanpaa <djhaanpaa@gmail.com>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/
package cmd

import (
	"log/slog"
	"os"

	"github.com/Simple-Hosting-Stack/ssbdt/internal/deployconfig"
	"github.com/Simple-Hosting-Stack/ssbdt/internal/deployexec"
	"github.com/Simple-Hosting-Stack/ssbdt/internal/platenv"
	"github.com/spf13/cobra"
)

// deployCmd represents the deploy command
var deployCmd = &cobra.Command{
	Use:   "deploy",
	Short: "Execute deployment",
	Long:  `Run deployment using a deployment configuration file (defaults to deploy.toml)`,
	Run: func(cmd *cobra.Command, args []string) {
		file := platenv.GetDeployConfigFileNameExists(cmd)
		envName, _ := cmd.Flags().GetString("env")
		if file != "" {
			slog.Info("Deployment configuration file found", "file", file)
		} else {
			slog.Error("Deployment configuration file not found")
		}
		config, errLoadDeployConfig := deployconfig.LoadDeployConfig(file)
		if errLoadDeployConfig != nil {
			slog.Error("Error loading deployment configuration", "error", errLoadDeployConfig)
			os.Exit(1)
		}

		errExecuteDeployment := deployexec.ExecuteDeployment(config, envName)
		if errExecuteDeployment != nil {
			slog.Error("Error executing deployment", "error", errExecuteDeployment)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(deployCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// deployCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// deployCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	deployCmd.Flags().StringP("file", "f", "", "Specify the deployment file to edit")
	deployCmd.Flags().StringP("env", "e", "default", "Specify the environment to deploy to")
}
