// dtools2
// Written by J.F. Gratton <jean-francois@famillegratton.net>
// Original timestamp: 2026/01/03 23:45
// Original filename: src/cmd/runBuildCommands.go

package cmd

import (
	"dtools2/rest"
	"dtools2/run_build"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:     "run [flags] IMAGE [COMMAND] [ARG...]",
	Aliases: []string{"run_build"},
	Short:   "Run a command in a new container",
	Example: "dtools run -it --rm alpine:latest /bin/sh",
	Args:    cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			os.Exit(125)
		}
		runner, ok := activeBackend.Runner()
		if !ok {
			notSupportedByBackend("run")
			os.Exit(125)
		}
		rest.Context = cmd.Context()

		image := args[0]
		command := []string{}
		if len(args) > 1 {
			command = args[1:]
		}

		exitCode, id, cerr := runner.Run(image, command)
		if cerr != nil {
			reportError(cerr)
			// 125: dtools/daemon failed to run the container (docker convention).
			os.Exit(125)
		}

		if run_build.RunDetach {
			if id != "" {
				fmt.Println(id)
			}
			return
		}

		// Attached mode: propagate the container process exit code, like `docker run`.
		os.Exit(exitCode)
	},
}

var buildCmd = &cobra.Command{
	Use:     "build [flags] PATH",
	Short:   "Build an image from a Dockerfile",
	Example: "dtools build -t myimg:latest -f Dockerfile .",
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		//fmt.Println(hftx.ErrorSign("COMMAND NOT YET IMPLEMENTED"))
		//os.Exit(2)
		if activeBackend == nil {
			reportError("Backend not initialized")
			os.Exit(1)
		}
		builder, ok := activeBackend.Builder()
		if !ok {
			notSupportedByBackend("build")
			os.Exit(1)
		}
		rest.Context = cmd.Context()

		if err := builder.Build(args[0]); err != nil {
			reportError(err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(runCmd, buildCmd)

	// Match `docker run`: stop parsing dtools flags once the image is seen, so
	// everything after it (e.g. `sh -c '...'`) is passed to the container verbatim.
	runCmd.Flags().SetInterspersed(false)

	runCmd.Flags().BoolVarP(&run_build.RunDetach, "detach", "d", false, "Run container in background and print container ID")
	runCmd.Flags().BoolVarP(&run_build.RunInteractive, "interactive", "i", false, "Keep STDIN open even if not attached")
	runCmd.Flags().BoolVarP(&run_build.RunTTY, "tty", "t", false, "Allocate a pseudo-TTY")
	runCmd.Flags().BoolVar(&run_build.RunRemove, "rm", false, "Automatically remove the container when it exits")
	runCmd.Flags().StringVar(&run_build.RunName, "name", "", "Assign a name to the container")
	runCmd.Flags().StringVarP(&run_build.RunUser, "user", "u", "", "Username or UID (format: <name|uid>[:<group|gid>])")
	runCmd.Flags().StringVarP(&run_build.RunWorkdir, "workdir", "w", "", "Working directory inside the container")
	runCmd.Flags().StringArrayVarP(&run_build.RunEnv, "env", "e", nil, "Set environment variables")
	runCmd.Flags().StringArrayVarP(&run_build.RunPublish, "publish", "p", nil, "Publish a container's port(s) to the host")
	runCmd.Flags().StringArrayVarP(&run_build.RunVolume, "volume", "v", nil, "Bind mount a volume")
	runCmd.Flags().StringArrayVar(&run_build.RunMount, "mount", nil, "Attach a filesystem mount to the container (e.g. type=bind,src=/host,dst=/ctr,ro)")
	runCmd.Flags().StringVar(&run_build.RunNetwork, "network", "", "Connect a container to a network")
	runCmd.Flags().StringVar(&run_build.RunEntrypoint, "entrypoint", "", "Overwrite the default ENTRYPOINT of the image")
	runCmd.Flags().StringVarP(&run_build.RunHostname, "hostname", "", "", "Container host name")
	runCmd.Flags().StringArrayVar(&run_build.RunUlimits, "ulimit", []string{}, "Ulimit settings (e.g. nofile=1024:2048)")

	buildCmd.Flags().StringVarP(&run_build.Dockerfile, "file", "f", "Dockerfile", "Name of the Dockerfile (relative to PATH)")
	buildCmd.Flags().StringArrayVarP(&run_build.Tags, "tag", "t", nil, "Name and optional tag in the 'name:tag' format")
	buildCmd.Flags().StringArrayVar(&run_build.BuildArgs, "build-arg", nil, "Set build-time variables")
	buildCmd.Flags().BoolVar(&run_build.NoCache, "no-cache", false, "Do not use cache when building the image")
	buildCmd.Flags().BoolVar(&run_build.Pull, "pull", false, "Always attempt to pull a newer version of the base images")
	buildCmd.Flags().BoolVar(&run_build.RemoveIntermediate, "rm", true, "Remove intermediate containers after a successful build")
	buildCmd.Flags().BoolVar(&run_build.ForceRemoveIntermediate, "force-rm", false, "Always remove intermediate containers, even upon failure")
	buildCmd.Flags().BoolVar(&run_build.Compress, "compress", false, "Compress the build context sent to the daemon")
	buildCmd.Flags().BoolVar(&run_build.Load, "load", false, "No-op compatibility flag (image is always loaded into the local daemon)")
	buildCmd.Flags().StringVar(&run_build.Target, "target", "", "Set the target build stage to build")
	buildCmd.Flags().StringVar(&run_build.Platform, "platform", "", "Set platform if supported by the daemon")
	buildCmd.Flags().StringVar(&run_build.Progress, "progress", "auto", "Set type of progress output (auto|plain|tty)")

	// Shell completion: past run's IMAGE comes the command to run in it, nothing to complete there
	runCmd.ValidArgsFunction = completeArgs(imageNames)
	buildCmd.ValidArgsFunction = completeArgs(dirCompletion)
	mustRegisterFlagCompletion(runCmd, "network", networkNames)
	mustRegisterFlagCompletion(runCmd, "volume", completeRunVolume)
	mustRegisterFlagCompletion(buildCmd, "progress", cobra.FixedCompletions(
		[]cobra.Completion{"auto", "plain", "tty"}, cobra.ShellCompDirectiveNoFileComp))
}
