// dtools2
// Written by J.F. Gratton <jean-francois@famillegratton.net>
// Original timestamp: 2026/01/03 23:34
// Original filename: src/cmd/extraCommands.go

package cmd

import (
	"dtools2/extras"
	"dtools2/rest"
	"fmt"
	"os"
	"strings"

	hftx "github.com/jeanfrancoisgratton/helperFunctions/v5/terminalfx"
	"github.com/spf13/cobra"
)

var copyCmd = &cobra.Command{
	Use:     "cp",
	Aliases: []string{"copy"},
	Short:   "Copy a file to or from a container",
	Example: "dtools cp { container_name:path host_path | host_path container:path }",
	Args:    cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		copier, ok := activeBackend.FileCopier()
		if !ok {
			notSupportedByBackend("cp")
			return
		}
		nContainers := 0
		if strings.Contains(args[0], ":") {
			nContainers++
		}
		if strings.Contains(args[1], ":") {
			nContainers++
		}

		if nContainers == 0 || nContainers == 2 {
			fmt.Println(hftx.ErrorSign("You must specify a container name:path in one of the arguments"))
			return
		}

		rest.Context = cmd.Context()
		if err := copier.Copy(args[0], args[1]); err != nil {
			reportError(err)
		}
		return
	},
}

var execCmd = &cobra.Command{
	Use:     "exec [flags] CONTAINER COMMAND [ARG...]",
	Short:   "Run a command in a running container",
	Example: "dtools exec -it mycontainer /bin/sh",
	Args:    cobra.MinimumNArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			os.Exit(1)
		}
		runner, ok := activeBackend.Runner()
		if !ok {
			notSupportedByBackend("exec")
			os.Exit(1)
		}
		rest.Context = cmd.Context()

		container := args[0]
		command := args[1:]

		exitCode, cerr := runner.Exec(container, command)
		if cerr != nil {
			reportError(cerr)
			os.Exit(1)
		}
		os.Exit(exitCode)
	},
}

var logsCmd = &cobra.Command{
	Use:     "logs [flags] CONTAINER",
	Aliases: []string{"log"},
	Short:   "Fetch the logs of a container",
	Example: "dtools logs -t -n 200 -f mycontainer",
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		runner, ok := activeBackend.Runner()
		if !ok {
			notSupportedByBackend("logs")
			return
		}
		rest.Context = cmd.Context()

		if cerr := runner.Logs(args[0]); cerr != nil {
			reportError(cerr)
			return
		}
	},
}

func init() {
	rootCmd.AddCommand(execCmd, logsCmd, copyCmd)

	execCmd.Flags().BoolVarP(&extras.Interactive, "interactive", "i", false, "Keep STDIN open even if not attached")
	execCmd.Flags().BoolVarP(&extras.AllocateTTY, "tty", "t", false, "Allocate a pseudo-TTY")
	execCmd.Flags().StringVarP(&extras.User, "user", "u", "", "Username or UID (format: <name|uid>[:<group|gid>])")
	logsCmd.Flags().BoolVarP(&extras.LogTimestamps, "timestamps", "t", false, "Show timestamps")
	logsCmd.Flags().IntVarP(&extras.LogTail, "tail", "n", -1, "Number of lines to show from the end of the logs (-1 means all)")
	logsCmd.Flags().BoolVarP(&extras.LogFollow, "follow", "f", false, "Follow log output")

	// Shell completion: past exec's CONTAINER comes the command to run in it, nothing to complete there
	execCmd.ValidArgsFunction = completeArgs(containerNames(isRunning))
	logsCmd.ValidArgsFunction = completeArgs(containerNames(nil))
	copyCmd.ValidArgsFunction = completeCp
}
