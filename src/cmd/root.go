// dtools2
// src/cmd/root.go

package cmd

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"dtools2/backend"
	"dtools2/backend/containerdbackend"
	"dtools2/backend/restbackend"
	"dtools2/extras"
	"dtools2/rest"

	hftx "github.com/jeanfrancoisgratton/helperFunctions/v5/terminalfx"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:          "dtools",
	SilenceUsage: true,
	Short:        "Docker / Podman client",
	Long: `dtools is a lightweight Docker/Podman client that talks directly
to the daemon's REST API (local Unix socket or remote TCP, with optional TLS).`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		if activeBackend != nil || !needsBackend(cmd) {
			return
		}

		if err := validateRuntimeFlags(cmd); err != nil {
			reportError(err.Error())
			return
		}

		b, picked, err := newBackend(cmd)
		if err != nil {
			reportError("Failed to initialize the backend: " + err.Error())
			return
		}
		if rest.ConnectURI != "" && !rest.QuietOutput {
			fmt.Printf("%s: %s\n\n", hftx.InfoSign("Connected to"), hftx.Blue(rest.ConnectURI))
		}
		// Only announce the backend when something surprising happened
		// (docker/podman was unreachable and we fell back to containerd).
		// The expected case — explicit --runtime, or auto-detect resolving
		// to docker/podman as usual — stays quiet; use `dtools backend
		// active` to check which backend is in play on demand.
		if picked != "" && !rest.QuietOutput {
			fmt.Fprintf(os.Stderr, "Using backend: %s%s\n", b.Name(), picked)
		}
		activeBackend = b
		return
	},
}

// validateRuntimeFlags rejects --runtime / -H combinations that cannot work
func validateRuntimeFlags(cmd *cobra.Command) error {
	switch Runtime {
	case "", "docker", "podman", "containerd":
		// valid
	default:
		return fmt.Errorf("Unknown --runtime %q: must be one of \"\" (auto), \"docker\", \"podman\", \"containerd\"", Runtime)
	}

	if Runtime == "containerd" && cmd.Flags().Changed("host") {
		return errors.New("--host/-H is not supported with --runtime=containerd: containerd is local-only")
	}
	return nil
}

// newBackend connects to the backend selected by the global flags, without printing anything
// (shell completion shares it, and its stdout must only carry completion candidates).
// picked is non-empty when auto-detection fell back to containerd.
func newBackend(cmd *cobra.Command) (b backend.Backend, picked string, err error) {
	// Auto-detect only makes sense when the user hasn't pinned down where
	// to connect: an explicit -H means "talk to this REST endpoint", and
	// falling back to a local containerd if that's unreachable would
	// silently switch to an unrelated daemon instead of surfacing the
	// real connection error.
	autoDetect := Runtime == "" && !cmd.Flags().Changed("host")

	switch {
	case Runtime == "containerd":
		b, err = containerdbackend.New(cmd.Context(), ContainerdSocket, ContainerdNamespace, AllNamespaces)

	case autoDetect:
		// Probe with a short, throwaway client first: FastFailTimeout also
		// becomes the transport's ResponseHeaderTimeout for every request
		// a client ever makes, not just this reachability check. Reusing
		// the probe's client for the whole session would leave every
		// later request (pull, delete, ...) with only a few seconds to
		// receive response headers. So on a successful probe we build a
		// fresh client with the normal (possibly user-configured) timeout
		// instead of keeping the probe's client around.
		probeCfg := restConfigFromFlags()
		if !cmd.Flags().Changed("fast-fail") {
			probeCfg.FastFailTimeout = autoDetectProbeTimeout
		}
		if _, probeErr := restbackend.New(cmd.Context(), probeCfg); probeErr == nil {
			b, err = restbackend.New(cmd.Context(), restConfigFromFlags())
		} else {
			var cdErr error
			b, cdErr = containerdbackend.New(cmd.Context(), ContainerdSocket, ContainerdNamespace, AllNamespaces)
			if cdErr != nil {
				err = fmt.Errorf("no container runtime found:\n  docker/podman: %s\n  containerd: %s", probeErr, cdErr)
			} else {
				picked = " (docker/podman unreachable, fell back to containerd)"
			}
		}

	default: // Runtime == "docker" or "podman"
		b, err = restbackend.New(cmd.Context(), restConfigFromFlags())
	}
	return b, picked, err
}

const autoDetectProbeTimeout = 3 * time.Second

func restConfigFromFlags() rest.Config {
	return rest.Config{
		Host:               rest.ConnectURI,
		APIVersion:         APIVersion,
		UseTLS:             UseTLS,
		CACertPath:         TLSCACert,
		CertPath:           TLSCert,
		KeyPath:            TLSKey,
		InsecureSkipVerify: TLSSkipVerify,
		FastFailTimeout:    time.Duration(rest.FastFailTimeoutSeconds) * time.Second,
		SessionTimeout:     time.Duration(rest.SessionTimeoutMinutes) * time.Minute,
	}
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Shows the software version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(hftx.White("dtools v" + buildVersion + " (" + buildDate + "), Go version = v" + strings.TrimPrefix(runtime.Version(), "go") + " (" + runtime.GOARCH + ")"))
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil || commandFailed {
		os.Exit(1)
	}
}

// commandFailed is set by reportError, so that a failed command makes dtools exit non-zero
// (like docker), even though the commands themselves only print their errors
var commandFailed bool

// reportError prints a command's error and records the failure for the exit code
func reportError(err any) {
	fmt.Println(err)
	commandFailed = true
}

// noBackendAnnotation marks commands (and their subcommands) that never talk to the daemon,
// so that no backend is initialized (nor probed) for them
const noBackendAnnotation = "dtools/noBackend"

func needsBackend(cmd *cobra.Command) bool {
	// Cobra's hidden shell-completion command runs the root PersistentPreRun too: connecting there
	// would probe the daemon on every TAB (even to complete a subcommand's name) and could print
	// to stdout, which the shell reads as candidates. Completion functions connect on their own
	// (completionBackend), once the flags of the command being completed are parsed.
	if cmd.Name() == cobra.ShellCompRequestCmd || cmd.Name() == cobra.ShellCompNoDescRequestCmd {
		return false
	}
	for c := cmd; c != nil; c = c.Parent() {
		if _, ok := c.Annotations[noBackendAnnotation]; ok {
			return false
		}
	}
	return true
}

// rootShortcut returns a root-level copy of a group subcommand under another name, e.g.
// `dtools inspv` for `dtools volume inspect`. Registering the subcommand itself at the root would
// make several commands share one name there ("inspect" for containers, volumes, networks and
// images), and cobra would pick one of them arbitrarily. Only for subcommands without local flags.
func rootShortcut(name string, c *cobra.Command) *cobra.Command {
	var aliases []string
	for _, a := range c.Aliases {
		if a != name {
			aliases = append(aliases, a)
		}
	}
	return &cobra.Command{
		Use:     name + strings.TrimPrefix(c.Use, c.Name()),
		Aliases: aliases,
		Short:   c.Short,
		Long:    c.Long,
		Example: c.Example,
		Args:    c.Args,
		Run:     c.Run,

		ValidArgsFunction: c.ValidArgsFunction,
	}
}

func markNoBackend(cmds ...*cobra.Command) {
	for _, c := range cmds {
		if c.Annotations == nil {
			c.Annotations = map[string]string{}
		}
		c.Annotations[noBackendAnnotation] = "true"
	}
}

func init() {
	rootCmd.DisableAutoGenTag = true
	rootCmd.CompletionOptions.DisableDefaultCmd = true

	rootCmd.AddCommand(completionCmd, versionCmd)

	// These only touch local files or a registry, never the daemon
	markNoBackend(versionCmd, completionCmd, completionBashCmd, completionZshCmd, loginCmd,
		blCmd, blListCmd, blAddCmd, blRemoveCmd, envCmd, envAddCmd, envRemoveCmd, getCmd, getCatalogCmd, getTagsCmd)

	// Global flags.
	rootCmd.PersistentFlags().BoolVarP(&extras.Debug, "debug", "D", false, "Enable debug output on stderr")
	rootCmd.PersistentFlags().BoolVar(&extras.OutputJSON, "json", false, "Output JSON instead of formatted tables")
	rootCmd.PersistentFlags().BoolVarP(&rest.QuietOutput, "quiet", "q", false, "Quiet output")
	rootCmd.PersistentFlags().StringVarP(&rest.ConnectURI, "host", "H", "", "Docker daemon host (e.g. unix:///var/run_build/docker.sock, tcp://host:2376)")
	rootCmd.PersistentFlags().StringVarP(&APIVersion, "api-version", "V", "", "Docker API version (e.g. 1.43); if empty, auto-negotiate with the daemon")
	rootCmd.PersistentFlags().BoolVarP(&UseTLS, "tls", "T", false, "Use TLS when connecting to the daemon (for tcp:// hosts)")
	rootCmd.PersistentFlags().IntVar(&rest.FastFailTimeoutSeconds, "fast-fail", rest.FastFailTimeoutSeconds, "HTTP fast-fail timeout in seconds (dial/TLS handshake/headers)")
	rootCmd.PersistentFlags().IntVar(&rest.SessionTimeoutMinutes, "session-timeout", rest.SessionTimeoutMinutes, "HTTP session timeout in minutes for finite long operations (pull/build/cp/save/load); 0 disables")
	rootCmd.PersistentFlags().StringVar(&Runtime, "runtime", "", "Container runtime backend to use: \"\", \"docker\" or \"podman\" (REST API) or \"containerd\"")
	rootCmd.PersistentFlags().StringVar(&ContainerdSocket, "containerd-socket", containerdbackend.DefaultSocket, "containerd gRPC socket path (only used with --runtime=containerd)")
	rootCmd.PersistentFlags().StringVarP(&ContainerdNamespace, "namespace", "N", containerdbackend.DefaultNamespace, "containerd namespace to operate in (only used with --runtime=containerd)")
	rootCmd.PersistentFlags().BoolVarP(&AllNamespaces, "all-namespaces", "A", false, "containerd: list across all namespaces instead of just --namespace (list operations only; lifecycle/prune stay scoped to --namespace)")

	mustRegisterFlagCompletion(rootCmd, "runtime", cobra.FixedCompletions(
		[]cobra.Completion{"docker", "podman", "containerd"}, cobra.ShellCompDirectiveNoFileComp))
	for _, c := range []*cobra.Command{versionCmd, completionBashCmd, completionZshCmd} {
		c.ValidArgsFunction = noCompletion
	}
}
