// cmd/containersCommands.go
// dtools2
// Written by J.F. Gratton <jean-francois@famillegratton.net>
// Original timestamp: 2025/11/24 20:20
// Original filename: src/cmd/containersCommands.go

package cmd

import (
	"dtools2/containers"
	"dtools2/extras"
	"dtools2/rest"

	"github.com/spf13/cobra"
)

// containerCmd groups container-related subcommands.
var containerCmd = &cobra.Command{
	Use:     "container",
	Aliases: []string{"containers", "cont", "con"},
	Short:   "Manage containers",
	Long:    "Manage containers via the Docker/Podman API (pull, list, etc.).",
}

var containerListCmd = &cobra.Command{
	Use:     "lsc [flags]",
	Example: "dtools containers lsc [-r|-a]]",
	Short:   "List the containers",
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		rest.Context = cmd.Context()
		errCode := activeBackend.Containers().List(true)
		if errCode != nil {
			reportError(errCode)
		}
		return
	},
}

var containerInfoCmd = &cobra.Command{
	Use:     "info",
	Example: "dtools container info CONTAINER_NAME",
	Short:   "Show extended info on a container",
	Args:    cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		rest.Context = cmd.Context()

		if errCode := activeBackend.Containers().Info(args[0]); errCode != nil {
			reportError(errCode)
		}
		return
	},
}

var containerRemoveCmd = &cobra.Command{
	Use:     "rmc [flags]",
	Example: "dtools container rmc [-f] [-k] [-r]  container1 [container2..containerN]",
	Short:   "Remove one or many containers",
	Args:    cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		rest.Context = cmd.Context()
		if errCode := activeBackend.Containers().Remove(args); errCode != nil {
			reportError(errCode)
		}
		return
	},
}

var containerPauseCmd = &cobra.Command{
	Use:     "pause",
	Example: "dtools pause container1 [container2..containerN]",
	Short:   "Pause one or many containers",
	Args:    cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		rest.Context = cmd.Context()
		if errCode := activeBackend.Containers().Pause(args); errCode != nil {
			reportError(errCode)
		}
		return
	},
}

var containerUnpauseCmd = &cobra.Command{
	Use:     "unpause",
	Example: "dtools unpause container1 [container2..containerN]",
	Short:   "Unpause one or many containers",
	Args:    cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		rest.Context = cmd.Context()
		if errCode := activeBackend.Containers().Unpause(args); errCode != nil {
			reportError(errCode)
		}
		return
	},
}

var containerStartCmd = &cobra.Command{
	Use:     "start",
	Aliases: []string{"up"},
	Example: "dtools start  container1 [container2..containerN]",
	Short:   "Start one or many containers",
	Args:    cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		rest.Context = cmd.Context()
		if errCode := activeBackend.Containers().Start(args); errCode != nil {
			reportError(errCode)
		}
		return
	},
}

var containerStartAllCmd = &cobra.Command{
	Use:     "startall",
	Example: "dtools startall",
	Short:   "Start all non-running containers",
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		rest.Context = cmd.Context()
		if errCode := activeBackend.Containers().StartAll(); errCode != nil {
			reportError(errCode)
		}
		return
	},
}

var containerStopCmd = &cobra.Command{
	Use:     "stop",
	Aliases: []string{"down"},
	Example: "dtools stop  container1 [container2..containerN]",
	Short:   "Stop one or many containers",
	Long:    "Using a timeout of 0 (-t 0) will stop them concurrently, but conclusion is still dependent on the containers gracefully shut down",
	Args:    cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		rest.Context = cmd.Context()
		if errCode := activeBackend.Containers().Stop(args); errCode != nil {
			reportError(errCode)
		}
		return
	},
}

var containerStopAllCmd = &cobra.Command{
	Use:     "stopall",
	Example: "dtools stopall",
	Short:   "Stop all running containers",
	Long:    "Using a timeout of 0 (-t 0) will stop them concurrently, but conclusion is still dependent on the containers gracefully shut down",
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		rest.Context = cmd.Context()
		if errCode := activeBackend.Containers().StopAll(); errCode != nil {
			reportError(errCode)
		}
		return
	},
}

var containerRenameCmd = &cobra.Command{
	Use:     "rename",
	Example: "dtools rename OLD_NAME NEW_NAME",
	Short:   "Rename a container",
	Args:    cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		rest.Context = cmd.Context()
		if errCode := activeBackend.Containers().Rename(args[0], args[1]); errCode != nil {
			reportError(errCode)
		}
		return
	},
}

var containerKillCmd = &cobra.Command{
	Use:     "kill",
	Example: "dtools kill  container1 [container2..containerN]",
	Short:   "Kill one or many containers",
	Args:    cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		rest.Context = cmd.Context()
		if errCode := activeBackend.Containers().Kill(args); errCode != nil {
			reportError(errCode)
		}
		return
	},
}

var containerKillAllCmd = &cobra.Command{
	Use:     "killall",
	Example: "dtools killall",
	Short:   "Kill all running containers",
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		rest.Context = cmd.Context()
		if errCode := activeBackend.Containers().KillAll(); errCode != nil {
			reportError(errCode)
		}
		return
	},
}

var containerRestartCmd = &cobra.Command{
	Use:     "restart",
	Example: "dtools restart container1 [container2..containerN]",
	Short:   "Restart one or many containers",
	Args:    cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		rest.Context = cmd.Context()
		if errCode := activeBackend.Containers().Restart(args); errCode != nil {
			reportError(errCode)
		}
		return
	},
}

var containerRestartAllCmd = &cobra.Command{
	Use:     "restartall",
	Example: "dtools restartall",
	Short:   "Restart all running containers",
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		rest.Context = cmd.Context()
		if errCode := activeBackend.Containers().RestartAll(); errCode != nil {
			reportError(errCode)
		}
		return
	},
}

var containerAttachCmd = &cobra.Command{
	Use:     "attach",
	Example: "dtools container attach CONTAINER_NAME",
	Short:   "Attach a tty to CONTAINER_NAME",
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		rest.Context = cmd.Context()

		runner, ok := activeBackend.Runner()
		if !ok {
			notSupportedByBackend("container attach")
			return
		}
		if errCode := runner.Attach(args[0]); errCode != nil {
			reportError(errCode)
		}
		return
	},
}

var containerInspectCmd = &cobra.Command{
	Use:     "inspect CONTAINER",
	Aliases: []string{"inspc"},
	Example: "dtools inspect my-container",
	Short:   "Display detailed information about a container",
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		rest.Context = cmd.Context()

		if errCode := activeBackend.Containers().Inspect(args[0]); errCode != nil {
			reportError(errCode)
		}
		return
	},
}

var containerPortCmd = &cobra.Command{
	Use:     "port CONTAINER [PRIVATE_PORT[/PROTO]]",
	Example: "dtools port my-container [80/tcp]",
	Short:   "List port mappings or a specific mapping for the container",
	Args:    cobra.RangeArgs(1, 2),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		rest.Context = cmd.Context()

		filter := ""
		if len(args) == 2 {
			filter = args[1]
		}
		if errCode := activeBackend.Containers().Port(args[0], filter); errCode != nil {
			reportError(errCode)
		}
		return
	},
}

func init() {
	rootCmd.AddCommand(containerCmd, containerListCmd, containerRemoveCmd, containerStartCmd, containerStopCmd,
		containerRenameCmd, containerKillCmd, containerRestartCmd, containerPauseCmd, containerUnpauseCmd)
	containerCmd.AddCommand(containerListCmd, containerInfoCmd, containerRemoveCmd, containerPauseCmd,
		containerUnpauseCmd, containerStartCmd, containerStartAllCmd, containerStopCmd, containerStopAllCmd,
		containerRenameCmd, containerKillCmd, containerKillAllCmd, containerRestartCmd,
		containerRestartAllCmd, containerAttachCmd, containerInspectCmd, containerPortCmd)

	containerRestartCmd.Flags().BoolVarP(&containers.KillSwitch, "kill", "k", false, "force kill of container")
	containerRestartAllCmd.Flags().BoolVarP(&containers.KillSwitch, "kill", "k", false, "force kill of container")
	containerStopCmd.Flags().IntVarP(&containers.StopTimeout, "timeout", "t", 10, "timeout (seconds) when stopping containers; 0 to stop all concurrently")
	containerStopAllCmd.Flags().IntVarP(&containers.StopTimeout, "timeout", "t", 10, "timeout (seconds) when stopping containers; 0 to stop all concurrently")
	containerRemoveCmd.Flags().BoolVarP(&containers.ForceRemoveContainer, "force", "f", false, "force removal of container")
	containerRemoveCmd.Flags().BoolVarP(&containers.RemoveUnamedVolumes, "remove-vols", "r", true, "remove non-named volume")
	containerRemoveCmd.Flags().BoolVarP(&containers.RemoveBlacklisted, "blacklist", "B", false, "remove container even if blacklisted")
	containerListCmd.Flags().BoolVarP(&containers.OnlyRunningContainers, "running", "r", false, "List only the running containers")
	containerListCmd.Flags().BoolVarP(&containers.ExtendedContainerInfo, "extended", "x", false, "Show extended container info")
	containerListCmd.Flags().StringVarP(&extras.OutputFile, "file", "F", "", "Write JSON output to a file")
	containerListCmd.Flags().StringVar(&extras.OutputFormat, "format", "", "Output only the values for the given field (or comma-separated fields) as plaintext")

	// Shell completion: only the containers a command can act on are offered (stopped ones for start...)
	containerInfoCmd.ValidArgsFunction = completeArgs(containerNames(nil))
	containerRemoveCmd.ValidArgsFunction = completeVariadic(containerNames(nil))
	containerPauseCmd.ValidArgsFunction = completeVariadic(containerNames(isRunning))
	containerUnpauseCmd.ValidArgsFunction = completeVariadic(containerNames(isPaused))
	containerStartCmd.ValidArgsFunction = completeVariadic(containerNames(isStopped))
	containerStopCmd.ValidArgsFunction = completeVariadic(containerNames(isUp))
	containerKillCmd.ValidArgsFunction = completeVariadic(containerNames(isUp))
	containerRestartCmd.ValidArgsFunction = completeVariadic(containerNames(nil))
	containerRenameCmd.ValidArgsFunction = completeArgs(containerNames(nil), noCompletion)
	containerAttachCmd.ValidArgsFunction = completeArgs(containerNames(isRunning))
	containerInspectCmd.ValidArgsFunction = completeArgs(containerNames(nil))
	containerPortCmd.ValidArgsFunction = completeArgs(containerNames(isUp), noCompletion)
	for _, c := range []*cobra.Command{containerListCmd, containerStartAllCmd, containerStopAllCmd, containerKillAllCmd, containerRestartAllCmd} {
		c.ValidArgsFunction = noCompletion
	}
}
