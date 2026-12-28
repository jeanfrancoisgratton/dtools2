// dtools2
// Original filename: src/cmd/completion_funcs.go
// Dynamic shell completion: the functions behind the commands' ValidArgsFunction and flag
// completions, offering the daemon's container/image/network/volume names on TAB.
//
// The scripts from `dtools completion {bash|zsh}` call `dtools __complete <words>` on every TAB;
// cobra then parses that command line and calls the completion function of the command being
// completed. Whatever goes to stdout is read by the shell as candidates, so nothing here may
// print to stdout: errors go to stderr (ignored by the shell, but shown when running
// `dtools __complete ...` by hand to debug).

package cmd

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"dtools2/backend"
	"dtools2/blacklist"
	"dtools2/env"
	"dtools2/extras"
	"dtools2/registry"
	"dtools2/rest"
	"dtools2/system"

	ce "github.com/jeanfrancoisgratton/customError/v3"
	"github.com/spf13/cobra"
)

// completionBackend connects to the daemon for a completion function, honouring the global flags
// typed on the command line being completed (-H, --runtime...). Returns nil if it cannot connect.
func completionBackend(cmd *cobra.Command) backend.Backend {
	if activeBackend != nil {
		return activeBackend
	}
	if rest.Context = cmd.Context(); rest.Context == nil {
		rest.Context = context.Background()
		cmd.SetContext(rest.Context)
	}
	if err := validateRuntimeFlags(cmd); err != nil {
		cobra.CompErrorln(err.Error())
		return nil
	}
	b, _, err := newBackend(cmd)
	if err != nil {
		cobra.CompErrorln("Failed to initialize the backend: " + err.Error())
		return nil
	}
	activeBackend = b
	return b
}

// nameLister fetches one kind of resource names from a backend
type nameLister func(b backend.Backend) ([]backend.NameInfo, *ce.CustomError)

func listContainers(b backend.Backend) ([]backend.NameInfo, *ce.CustomError) {
	return b.Containers().Names()
}

func listImages(b backend.Backend) ([]backend.NameInfo, *ce.CustomError) {
	return b.Images().Names()
}

func listNetworks(b backend.Backend) ([]backend.NameInfo, *ce.CustomError) {
	if svc, ok := b.Networks(); ok {
		return svc.Names()
	}
	return nil, nil
}

func listVolumes(b backend.Backend) ([]backend.NameInfo, *ce.CustomError) {
	if svc, ok := b.Volumes(); ok {
		return svc.Names()
	}
	return nil, nil
}

// Container state filters, so that e.g. `start` only offers stopped containers. The states are
// docker/podman's, plus containerd's own ("stopped", for a container whose task exited).

func isRunning(n backend.NameInfo) bool { return n.State == "running" }
func isPaused(n backend.NameInfo) bool  { return n.State == "paused" }
func isUp(n backend.NameInfo) bool      { return isRunning(n) || isPaused(n) }
func isStopped(n backend.NameInfo) bool {
	return n.State == "exited" || n.State == "created" || n.State == "stopped"
}

// daemonNames completes one argument with the resource names list returns that start with what
// was typed so far, keeping only those keep accepts (nil keeps them all)
func daemonNames(list nameLister, keep func(backend.NameInfo) bool) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
		b := completionBackend(cmd)
		if b == nil {
			return nil, cobra.ShellCompDirectiveError
		}
		names, err := list(b)
		if err != nil {
			cobra.CompErrorln(err.ErrorNoColor())
			return nil, cobra.ShellCompDirectiveError
		}
		var comps []cobra.Completion
		for _, n := range names {
			if (keep != nil && !keep(n)) || !strings.HasPrefix(n.Name, toComplete) {
				continue
			}
			if n.Desc != "" {
				comps = append(comps, cobra.CompletionWithDesc(n.Name, n.Desc))
			} else {
				comps = append(comps, n.Name)
			}
		}
		return comps, cobra.ShellCompDirectiveNoFileComp
	}
}

func containerNames(keep func(backend.NameInfo) bool) cobra.CompletionFunc {
	return daemonNames(listContainers, keep)
}

var (
	imageNames   = daemonNames(listImages, nil)
	networkNames = daemonNames(listNetworks, nil)
	volumeNames  = daemonNames(listVolumes, nil)
)

// noCompletion offers nothing, not even files: for new names (rename's NEW_NAME...) and free text
var noCompletion = cobra.NoFileCompletions

// fileCompletion lets the shell complete host file names
func fileCompletion(*cobra.Command, []string, string) ([]cobra.Completion, cobra.ShellCompDirective) {
	return nil, cobra.ShellCompDirectiveDefault
}

// dirCompletion lets the shell complete host directory names
func dirCompletion(*cobra.Command, []string, string) ([]cobra.Completion, cobra.ShellCompDirective) {
	return nil, cobra.ShellCompDirectiveFilterDirs
}

// completeArgs completes positional arguments with one completion function per position;
// arguments past the last one get no completion at all
func completeArgs(perArg ...cobra.CompletionFunc) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
		if len(args) >= len(perArg) {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return perArg[len(args)](cmd, args, toComplete)
	}
}

// completeVariadic is completeArgs, except that its last completion function also covers every
// argument after it, without offering again the names already typed (`rmi a b <TAB>` skips a and b)
func completeVariadic(perArg ...cobra.CompletionFunc) cobra.CompletionFunc {
	last := len(perArg) - 1
	return func(cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
		if len(args) < last {
			return perArg[len(args)](cmd, args, toComplete)
		}
		comps, directive := perArg[last](cmd, args, toComplete)
		typed := args[last:]
		var kept []cobra.Completion
		for _, c := range comps {
			name, _, _ := strings.Cut(c, "\t")
			if !slices.Contains(typed, name) {
				kept = append(kept, c)
			}
		}
		return kept, directive
	}
}

// withSuffix completes like fn, appending suffix to every candidate without a trailing space,
// so that the user can type on right after it (e.g. "mycontainer:" then a path)
func withSuffix(fn cobra.CompletionFunc, suffix string, cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
	comps, directive := fn(cmd, args, toComplete)
	if directive == cobra.ShellCompDirectiveError {
		return nil, directive
	}
	for i, c := range comps {
		name, desc, hasDesc := strings.Cut(c, "\t")
		comps[i] = name + suffix
		if hasDesc {
			comps[i] = cobra.CompletionWithDesc(name+suffix, desc)
		}
	}
	return comps, cobra.ShellCompDirectiveNoFileComp | cobra.ShellCompDirectiveNoSpace
}

// completeCp completes `cp`'s arguments: one is CONTAINER:PATH, the other a host path
func completeCp(cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
	switch {
	case len(args) >= 2:
		return nil, cobra.ShellCompDirectiveNoFileComp
	case strings.Contains(toComplete, ":"):
		// A path inside a container: there is no way to complete it
		return nil, cobra.ShellCompDirectiveNoFileComp
	case len(args) == 1 && strings.Contains(args[0], ":"):
		// The source is in a container, so the destination is on the host
		return nil, cobra.ShellCompDirectiveDefault
	}
	comps, directive := withSuffix(containerNames(nil), ":", cmd, args, toComplete)
	if len(args) == 0 && len(comps) == 0 {
		// Either side may be the container: what matches no container name is a host path
		return nil, cobra.ShellCompDirectiveDefault
	}
	return comps, directive
}

// completeRunVolume completes `run -v`: a host path (bind mount) or a volume name, both followed by :CONTAINER_PATH
func completeRunVolume(cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
	switch {
	case strings.Contains(toComplete, ":"):
		return nil, cobra.ShellCompDirectiveNoFileComp
	case strings.HasPrefix(toComplete, "/"), strings.HasPrefix(toComplete, "."), strings.HasPrefix(toComplete, "~"):
		return nil, cobra.ShellCompDirectiveDefault
	}
	return withSuffix(volumeNames, ":", cmd, args, toComplete)
}

// blacklistTypes completes a blacklist RESOURCE_TYPE
var blacklistTypes = cobra.FixedCompletions([]cobra.Completion{"container", "image", "network", "volume"}, cobra.ShellCompDirectiveNoFileComp)

// blacklistCandidates completes the names that `blacklist add RESOURCE_TYPE` can take: the
// daemon's resources of that type
func blacklistCandidates(cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
	var list nameLister
	switch strings.TrimSuffix(strings.ToLower(args[0]), "s") {
	case "container":
		list = listContainers
	case "image":
		list = listImages
	case "network":
		list = listNetworks
	case "volume":
		list = listVolumes
	default:
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return daemonNames(list, nil)(cmd, args, toComplete)
}

// blacklistedNames completes the names that `blacklist rmb RESOURCE_TYPE` can take: those
// blacklisted under that type
func blacklistedNames(_ *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
	rb, err := blacklist.Load()
	if err != nil {
		cobra.CompErrorln(err.ErrorNoColor())
		return nil, cobra.ShellCompDirectiveError
	}
	names, err := rb.List(strings.ToLower(args[0]))
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	var comps []cobra.Completion
	for _, n := range names {
		if strings.HasPrefix(n, toComplete) {
			comps = append(comps, n)
		}
	}
	return comps, cobra.ShellCompDirectiveNoFileComp
}

// registryRepositories completes the repositories in the catalog of the default registry (the one
// set by `dtools env add`)
func registryRepositories(cmd *cobra.Command, _ []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
	if env.RegConfigFile == "" {
		env.RegConfigFile = filepath.Join(os.Getenv("HOME"), ".config", "JFG", "dtools", "defaultRegistry.json")
	}
	reg, err := extras.GetDefaultRegistry(env.RegConfigFile)
	if err != nil {
		cobra.CompErrorln(err.ErrorNoColor())
		return nil, cobra.ShellCompDirectiveError
	}
	clt, err := registry.NewClient(reg)
	if err != nil {
		cobra.CompErrorln(err.ErrorNoColor())
		return nil, cobra.ShellCompDirectiveError
	}
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	payload, err := clt.CatalogJSON(ctx, nil)
	if err != nil {
		cobra.CompErrorln(err.ErrorNoColor())
		return nil, cobra.ShellCompDirectiveError
	}
	var catalog system.CatalogResponse
	if jerr := json.Unmarshal(payload, &catalog); jerr != nil {
		cobra.CompErrorln("Unable to decode the registry catalog: " + jerr.Error())
		return nil, cobra.ShellCompDirectiveError
	}
	var comps []cobra.Completion
	for _, repo := range catalog.Repositories {
		if strings.HasPrefix(repo, toComplete) {
			comps = append(comps, repo)
		}
	}
	return comps, cobra.ShellCompDirectiveNoFileComp
}

// mustRegisterFlagCompletion registers a flag's completion function; it can only fail on a
// programming error (unknown flag), caught by the tests
func mustRegisterFlagCompletion(cmd *cobra.Command, flag string, fn cobra.CompletionFunc) {
	if err := cmd.RegisterFlagCompletionFunc(flag, fn); err != nil {
		panic(err)
	}
}
