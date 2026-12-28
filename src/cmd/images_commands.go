// cmd/imagesCommands.go
// dtools2
// Written by J.F. Gratton <jean-francois@famillegratton.net>
// Original timestamp: 2025/11/18 22:01
// Original filename: src/cmd/imagesCommands.go

package cmd

import (
	"dtools2/extras"
	"dtools2/images"
	"dtools2/rest"

	"github.com/spf13/cobra"
)

// imgCmd groups image-related subcommands.
var imgCmd = &cobra.Command{
	Use:   "image",
	Short: "Manage docker/podman images",
	Long:  "Manage docker/podman images via the Docker/Podman API (pull, list, etc.).",
}

// imagePullCmd implements `dtools2 images pull`, wiring through to images.ImagePull().
// cmd/images.go

var imagePullCmd = &cobra.Command{
	Use:   "pull IMAGE",
	Short: "Pull an image from a registry",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}

		imageRef := args[0]
		rest.Context = cmd.Context()
		if err := activeBackend.Images().Pull(imageRef); err != nil {
			reportError(err)
		}
		return
	},
}

// imagePullCmd implements `dtools2 images pull`, wiring through to images.ImagePull().
// cmd/images.go

var imagePushCmd = &cobra.Command{
	Use:   "push IMAGE",
	Short: "Push an image to a registry",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}

		imageRef := args[0]
		rest.Context = cmd.Context()
		if err := activeBackend.Images().Push(imageRef); err != nil {
			reportError(err)
		}
		return
	},
}

var imageListCmd = &cobra.Command{
	Use:   "lsi",
	Short: "List images",
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}

		rest.Context = cmd.Context()
		if err := activeBackend.Images().List(true); err != nil {
			reportError(err)
		}
		return
	},
}

var imageTagCmd = &cobra.Command{
	Use:   "tag IMAGE:TAG IMAGE:NEWTAG",
	Short: "Tag image",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}

		rest.Context = cmd.Context()
		if err := activeBackend.Images().Tag(args[0], args[1]); err != nil {
			reportError(err)
		}
		return
	},
}

var imageRemoveCmd = &cobra.Command{
	Use:     "rmi IMAGE_NAME",
	Example: "dtools rmi [-B] [-f] image_name1 [image_name2..image_nameN]",
	Short:   "Remove image",
	Args:    cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}

		rest.Context = cmd.Context()
		if err := activeBackend.Images().Remove(args); err != nil {
			reportError(err)
		}
		return
	},
}

var imageLoadCmd = &cobra.Command{
	Use:   "load TARFILE",
	Short: "Load image(s) from a tar archive",
	Long:  `Note: the tarball may be xz, gzip or bzip2 compressed`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}

		rest.Context = cmd.Context()
		if err := activeBackend.Images().Load(args[0]); err != nil {
			reportError(err)
		}
		return
	},
}

var imageSaveCmd = &cobra.Command{
	Use:     "save TARFILE IMAGE [IMAGE...]",
	Short:   "Save one or more images to a tar archive",
	Long:    `Note: the tarball may be gzip or bzip2 compressed (xz compression not supported)`,
	Args:    cobra.MinimumNArgs(2),
	Example: "dtools save images.tar.gz alpine:latest busybox:latest",
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}

		outFile := args[0]
		imgs := args[1:]

		rest.Context = cmd.Context()
		if err := activeBackend.Images().Save(imgs, outFile); err != nil {
			reportError(err)
		}
		return
	},
}

var imageCommitCmd = &cobra.Command{
	Use:     "commit [OPTIONS] CONTAINER REPOSITORY:TAG",
	Short:   "Create a new image from a container's changes",
	Args:    cobra.ExactArgs(2),
	Example: "dtools commit -a \"J.F. Gratton\" -m \"snapshot\" -c 'CMD [\"/bin/sh\"]' myctr myrepo/myimg:debug",
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}

		containerRef := args[0]
		repoTag := args[1]

		rest.Context = cmd.Context()
		if err := activeBackend.Images().Commit(containerRef, repoTag, commitAuthor, commitMessage, commitChanges); err != nil {
			reportError(err)
		}
		return
	},
}

var imageInspectCmd = &cobra.Command{
	Use:     "inspect IMAGE",
	Aliases: []string{"inspi"},
	Example: "dtools inspi alpine:latest",
	Short:   "Display detailed information about an image",
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if activeBackend == nil {
			reportError("Backend not initialized")
			return
		}

		rest.Context = cmd.Context()
		if err := activeBackend.Images().Inspect(args[0]); err != nil {
			reportError(err)
		}
		return
	},
}

func init() {
	rootCmd.AddCommand(imgCmd, imagePullCmd, imagePushCmd, imageListCmd, imageTagCmd, imageRemoveCmd)
	imgCmd.AddCommand(imagePullCmd, imagePushCmd, imageListCmd, imageTagCmd, imageRemoveCmd, imageLoadCmd, imageSaveCmd, imageCommitCmd, imageInspectCmd)

	imagePullCmd.Flags().StringVarP(&imagePullRegistry, "registry", "r", "", "registry hostname to use for auth (e.g. registry.example.com:5000); empty for anonymous")
	imageRemoveCmd.Flags().BoolVarP(&images.ForceRemove, "force", "f", false, "Force remove image")
	imageRemoveCmd.Flags().BoolVarP(&images.RemoveBlacklisted, "blacklist", "B", false, "remove image even if blacklisted")
	imageListCmd.Flags().StringVarP(&extras.OutputFile, "file", "F", "", "Write JSON output to a file")
	imageListCmd.Flags().StringVar(&extras.OutputFormat, "format", "", "Output only the values for the given field (or comma-separated fields) as plaintext")

	imageCommitCmd.Flags().StringVarP(&commitAuthor, "author", "a", "", "Author (equivalent to docker commit -a)")
	imageCommitCmd.Flags().StringVarP(&commitMessage, "message", "m", "", "Commit message (equivalent to docker commit -m)")
	imageCommitCmd.Flags().StringArrayVarP(&commitChanges, "change", "c", nil, "Apply Dockerfile instruction to the created image (equivalent to docker commit -c). Can be specified multiple times")

	// Shell completion: the daemon's images (REPOSITORY:TAG). tag and commit offer them for the new
	// name too, as a starting point (the shell completes up to their common prefix)
	imagePullCmd.ValidArgsFunction = completeArgs(imageNames)
	imagePushCmd.ValidArgsFunction = completeArgs(imageNames)
	imageTagCmd.ValidArgsFunction = completeArgs(imageNames, imageNames)
	imageRemoveCmd.ValidArgsFunction = completeVariadic(imageNames)
	imageLoadCmd.ValidArgsFunction = completeArgs(fileCompletion)
	imageSaveCmd.ValidArgsFunction = completeVariadic(fileCompletion, imageNames)
	imageCommitCmd.ValidArgsFunction = completeArgs(containerNames(nil), imageNames)
	imageInspectCmd.ValidArgsFunction = completeArgs(imageNames)
	imageListCmd.ValidArgsFunction = noCompletion
}
