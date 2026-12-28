// cmd/networkCommands.go
// dtools2
// Written by J.F. Gratton <jean-francois@famillegratton.net>
// Original timestamp: 2025/12/14 20:22
// Original filename: src/cmd/networkCommands.go

package cmd

import (
	"dtools2/extras"
	"dtools2/networks"
	"dtools2/rest"

	"github.com/spf13/cobra"
)

var networkCmd = &cobra.Command{
	Use:     "network",
	Aliases: []string{"net"},
	Short:   "Manage docker/podman networks",
	Long:    "Manage docker networks via the Docker/Podman API.",
}

var networkListCmd = &cobra.Command{
	Use:   "lsn",
	Short: "List networks",
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		svc, ok := activeBackend.Networks()
		if !ok {
			notSupportedByBackend("network lsn")
			return
		}

		rest.Context = cmd.Context()
		if err := svc.List(true); err != nil {
			reportError(err)
		}
		return
	},
}

var networkCreateCmd = &cobra.Command{
	Use:     "create",
	Aliases: []string{"add"},
	Short:   "Create a network",
	Long: `
	Create a network to the daemon.
	You should note that a single daemon cannot have more than a single host or null network`,
	Example: "dtools net create NETWORK_NAME [flags]",
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		svc, ok := activeBackend.Networks()
		if !ok {
			notSupportedByBackend("network create")
			return
		}

		rest.Context = cmd.Context()
		if err := svc.Add(args[0]); err != nil {
			reportError(err)
		}
		return
	},
}

var networkRmCmd = &cobra.Command{
	Use:     "rmn",
	Short:   "Remove one or many networks",
	Example: "dtools net rmn network_name1 [network_name2..network_nameN]",
	Args:    cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		svc, ok := activeBackend.Networks()
		if !ok {
			notSupportedByBackend("network rmn")
			return
		}

		rest.Context = cmd.Context()
		if err := svc.Remove(args); err != nil {
			reportError(err)
		}
		return
	},
}

var networkAttachCmd = &cobra.Command{
	Use:     "connect",
	Aliases: []string{"attach", "att", "con"},
	Short:   "Connect (attach) a network to a container",
	Example: "dtools net connect NETWORK_NAME CONTAINER_NAME",
	Args:    cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		svc, ok := activeBackend.Networks()
		if !ok {
			notSupportedByBackend("network connect")
			return
		}

		rest.Context = cmd.Context()
		if err := svc.Attach(args[0], args[1]); err != nil {
			reportError(err)
		}
		return
	},
}

var networkDetachCmd = &cobra.Command{
	Use:     "disconnect",
	Aliases: []string{"detach", "det", "disc"},
	Short:   "Disconnect (detach) a network from a container",
	Example: "dtools net disconnect NETWORK_NAME CONTAINER_NAME",
	Args:    cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		svc, ok := activeBackend.Networks()
		if !ok {
			notSupportedByBackend("network disconnect")
			return
		}

		rest.Context = cmd.Context()
		if err := svc.Detach(args[0], args[1]); err != nil {
			reportError(err)
		}
		return
	},
}

var networkInspectCmd = &cobra.Command{
	Use:     "inspect NETWORK",
	Aliases: []string{"inspn"},
	Example: "dtools inspn my-network",
	Short:   "Display detailed information about a network",
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		svc, ok := activeBackend.Networks()
		if !ok {
			notSupportedByBackend("network inspect")
			return
		}

		rest.Context = cmd.Context()
		if err := svc.Inspect(args[0]); err != nil {
			reportError(err)
		}
		return
	},
}

func init() {
	rootCmd.AddCommand(networkCmd, networkListCmd, networkRmCmd)
	networkCmd.AddCommand(networkListCmd, networkCreateCmd, networkRmCmd, networkAttachCmd, networkDetachCmd, networkInspectCmd)

	networkDetachCmd.Flags().BoolVarP(&networks.ForceNetworkDetach, "force", "f", false, "force-detach the network from the container")
	networkCreateCmd.Flags().StringVarP(&networks.NetworkDriverName, "driver", "d", "bridge", "network driver network")
	networkCreateCmd.Flags().BoolVarP(&networks.NetworkEnableIPv6, "ipv6", "6", false, "enable IPv6 on the network")
	networkCreateCmd.Flags().BoolVarP(&networks.NetworkInternalUse, "internal", "i", false, "internal network only")
	networkCreateCmd.Flags().BoolVarP(&networks.NetworkAttachable, "attachable", "a", false, "network is attachable (no effect on bridged networks)")
	networkRmCmd.Flags().BoolVarP(&networks.RemoveBlacklisted, "blacklist", "B", false, "remove network even if blacklisted")
	networkListCmd.Flags().StringVarP(&extras.OutputFile, "file", "F", "", "Write JSON output to a file")
	networkListCmd.Flags().StringVar(&extras.OutputFormat, "format", "", "Output only the values for the given field (or comma-separated fields) as plaintext")

	// Shell completion
	networkRmCmd.ValidArgsFunction = completeVariadic(networkNames)
	networkAttachCmd.ValidArgsFunction = completeArgs(networkNames, containerNames(nil))
	networkDetachCmd.ValidArgsFunction = completeArgs(networkNames, containerNames(nil))
	networkInspectCmd.ValidArgsFunction = completeArgs(networkNames)
	networkCreateCmd.ValidArgsFunction = noCompletion
	networkListCmd.ValidArgsFunction = noCompletion
	mustRegisterFlagCompletion(networkCreateCmd, "driver", cobra.FixedCompletions(
		[]cobra.Completion{"bridge", "host", "ipvlan", "macvlan", "none", "overlay"}, cobra.ShellCompDirectiveNoFileComp))
}
