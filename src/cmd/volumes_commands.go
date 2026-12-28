// cmd/volumesCommands.go
// dtools2
// Written by J.F. Gratton <jean-francois@famillegratton.net>
// Original timestamp: 2025/12/31 13:42
// Original filename: src/cmd/volumesCommands.go

package cmd

import (
	"dtools2/extras"
	"dtools2/rest"
	"dtools2/volumes"

	"github.com/spf13/cobra"
)

var volumeCmd = &cobra.Command{
	Use:     "volume",
	Aliases: []string{"vol"},
	Short:   "Manage docker/podman volumes",
	Long:    "Manage docker volumes via the Docker/Podman API.",
}

var volumeListCmd = &cobra.Command{
	Use:   "lsv",
	Short: "List volumes",
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		svc, ok := activeBackend.Volumes()
		if !ok {
			notSupportedByBackend("volume lsv")
			return
		}

		rest.Context = cmd.Context()
		if err := svc.List(true); err != nil {
			reportError(err)
		}
		return
	},
}

var volumeRmCmd = &cobra.Command{
	Use:     "rmv",
	Example: "dtools volume rmv [flags] volume_name1 [volume_name2..volume_nameN]",
	Short:   "Remove one or many volumes",
	Long: `Remove docker volumes via the Docker/Podman API.
		Blacklisted volumes will not be removed, unless the -B flag is passed.`,
	Args: cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		svc, ok := activeBackend.Volumes()
		if !ok {
			notSupportedByBackend("volume rmv")
			return
		}

		rest.Context = cmd.Context()
		if err := svc.Remove(args); err != nil {
			reportError(err)
		}
		return
	},
}

var volumePruneCmd = &cobra.Command{
	Use:     "prune",
	Example: "dtools volume prune [flags]",
	Short:   "Prune volumes",
	Long: `Prune volumes via the Docker/Podman API.
		Blacklisted volumes will not be removed, unless the -B flag is passed.`,
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		svc, ok := activeBackend.Volumes()
		if !ok {
			notSupportedByBackend("volume prune")
			return
		}

		rest.Context = cmd.Context()
		if err := svc.Prune(); err != nil {
			reportError(err)
		}
		return
	},
}

var volumeCreateCmd = &cobra.Command{
	Use:     "create",
	Example: "dtools volume create [create flags]",
	Short:   "Create volumes",
	Args:    cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		svc, ok := activeBackend.Volumes()
		if !ok {
			notSupportedByBackend("volume create")
			return
		}

		rest.Context = cmd.Context()
		if err := svc.Create(args[0]); err != nil {
			reportError(err)
		}
		return
	},
}

var volumeInspectCmd = &cobra.Command{
	Use:     "inspect VOLUME",
	Aliases: []string{"inspv", "insv"},
	Example: "dtools inspv my-volume",
	Short:   "Display detailed information about a volume",
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		svc, ok := activeBackend.Volumes()
		if !ok {
			notSupportedByBackend("volume inspect")
			return
		}

		rest.Context = cmd.Context()
		if err := svc.Inspect(args[0]); err != nil {
			reportError(err)
		}
		return
	},
}

var volumeBackupCmd = &cobra.Command{
	Use:     "backup <volume> <archive.tar[.gz]>",
	Example: "dtools volume backup my-volume my-volume.tar.gz",
	Short:   "Backup a volume into a tarball",
	Long: `Backup a volume into a tarball.
The volume configuration (driver, driver options, labels) is saved in the archive along with its content.
Running containers using the volume are stopped for the duration of the backup, then restarted.`,
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		svc, ok := activeBackend.Volumes()
		if !ok {
			notSupportedByBackend("volume backup")
			return
		}

		rest.Context = cmd.Context()
		if err := svc.Backup(args[0], args[1]); err != nil {
			reportError(err)
		}
		return
	},
}

var volumeRestoreCmd = &cobra.Command{
	Use:     "restore <volume> <archive.tar[.{g|x}z]>",
	Example: "dtools volume restore my-volume my-volume.tar.gz",
	Short:   "Restore a volume from a tarball",
	Long: `Restore a volume from a tarball, replacing its content.
A missing volume is created with the configuration (driver, driver options, labels) saved in the archive.
An existing volume keeps its own configuration: only its content is wiped before the restore.`,
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}
		svc, ok := activeBackend.Volumes()
		if !ok {
			notSupportedByBackend("volume restore")
			return
		}

		rest.Context = cmd.Context()
		if err := svc.Restore(args[0], args[1]); err != nil {
			reportError(err)
		}
		return
	},
}

func init() {
	rootCmd.AddCommand(volumeCmd, volumeListCmd, volumeRmCmd)
	volumeCmd.AddCommand(volumeListCmd, volumeRmCmd, volumePruneCmd, volumeCreateCmd, volumeInspectCmd, volumeBackupCmd, volumeRestoreCmd)

	for _, c := range []*cobra.Command{volumeBackupCmd, volumeRestoreCmd} {
		c.Flags().StringVarP(&volumes.BackupImage, "image", "i", volumes.BackupImage, "image used for the temp container")
		c.Flags().BoolVarP(&volumes.NoCleanup, "no-cleanup", "n", false, "do not remove the temp container")
	}

	volumePruneCmd.Flags().BoolVarP(&volumes.RemoveBlackListed, "blacklist", "B", false, "remove volume even if blacklisted")
	volumePruneCmd.Flags().BoolVarP(&volumes.RemoveNamedVolumes, "all", "a", true, "remove anonymous AND non-anonymous volumes")
	volumeRmCmd.Flags().BoolVarP(&volumes.RemoveBlackListed, "blacklist", "B", false, "remove volume even if blacklisted")
	volumeRmCmd.Flags().BoolVarP(&volumes.ForceRemove, "force", "f", false, "force-remove volume")
	volumeCreateCmd.Flags().StringVarP(&volumes.CreateVolDriver, "driver", "d", "local", "volume driver")
	volumeListCmd.Flags().StringVarP(&extras.OutputFile, "file", "F", "", "Write JSON output to a file")
	volumeListCmd.Flags().StringVar(&extras.OutputFormat, "format", "", "Output only the values for the given field (or comma-separated fields) as plaintext")

	// Shell completion
	volumeRmCmd.ValidArgsFunction = completeVariadic(volumeNames)
	volumeInspectCmd.ValidArgsFunction = completeArgs(volumeNames)
	volumeBackupCmd.ValidArgsFunction = completeArgs(volumeNames, fileCompletion)
	volumeRestoreCmd.ValidArgsFunction = completeArgs(volumeNames, fileCompletion)
	for _, c := range []*cobra.Command{volumeCreateCmd, volumeListCmd, volumePruneCmd} {
		c.ValidArgsFunction = noCompletion
	}
	for _, c := range []*cobra.Command{volumeBackupCmd, volumeRestoreCmd} {
		mustRegisterFlagCompletion(c, "image", imageNames)
	}
}
