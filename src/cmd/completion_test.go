// dtools2
// Original filename: src/cmd/completion_test.go

package cmd

import (
	"dtools2/blacklist"
	"dtools2/internal/testutil"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// complete runs what the shell runs on TAB, `dtools __complete <words...>` (the last word being
// the one under completion), and returns the candidates (without descriptions) and the directive
func complete(t *testing.T, d *testutil.Daemon, words ...string) ([]string, string) {
	t.Helper()
	out, err := execute(t, append([]string{cobra.ShellCompRequestCmd, "-H", d.URL(), "--runtime", "docker"}, words...)...)
	if err != nil {
		t.Fatalf("__complete %v: %v (output %q)", words, err, out)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	directive := lines[len(lines)-1]
	if !strings.HasPrefix(directive, ":") {
		t.Fatalf("__complete %v: output %q does not end with the directive", words, out)
	}
	var names []string
	for _, l := range lines[:len(lines)-1] {
		name, _, _ := strings.Cut(l, "\t")
		names = append(names, name)
	}
	return names, directive
}

func completionDaemon(t *testing.T) *testutil.Daemon {
	t.Helper()
	d := fakeDaemon(t)
	d.Reply("GET /v1.50/containers/json", http.StatusOK, []any{
		testutil.Container("1", "web", "running"),
		testutil.Container("2", "db", "exited"),
		testutil.Container("3", "cache", "paused"),
		testutil.Container("4", "job", "created"),
	})
	d.Reply("GET /v1.50/images/json", http.StatusOK, []map[string]any{
		{"Id": "sha256:aaa", "RepoTags": []string{"nexus:9820/forgejo:44.1.1", "nexus:9820/forgejo:latest"}},
		{"Id": "sha256:bbb", "RepoTags": []string{"nexus:9820/elasticsearch:1.5.1"}},
		{"Id": "sha256:ccc", "RepoTags": []string{"<none>:<none>"}},
	})
	d.Reply("GET /v1.50/networks", http.StatusOK, []map[string]any{{"Name": "bridge"}, {"Name": "backend"}})
	d.Reply("GET /v1.50/volumes", http.StatusOK, map[string]any{"Volumes": []map[string]any{{"Name": "pgdata"}, {"Name": "esdata"}}})
	return d
}

func TestCompletionOffersDaemonResources(t *testing.T) {
	d := completionDaemon(t)
	cases := []struct {
		words []string
		want  []string
	}{
		{[]string{"push", ""}, []string{"nexus:9820/forgejo:44.1.1", "nexus:9820/forgejo:latest", "nexus:9820/elasticsearch:1.5.1"}},
		{[]string{"push", "nexus:9820/f"}, []string{"nexus:9820/forgejo:44.1.1", "nexus:9820/forgejo:latest"}},
		{[]string{"image", "push", "nexus:9820/e"}, []string{"nexus:9820/elasticsearch:1.5.1"}},
		// Only the containers the command can act on
		{[]string{"start", ""}, []string{"db", "job"}},
		{[]string{"stop", ""}, []string{"web", "cache"}},
		{[]string{"pause", ""}, []string{"web"}},
		{[]string{"unpause", ""}, []string{"cache"}},
		{[]string{"container", "inspect", ""}, []string{"web", "db", "cache", "job"}},
		{[]string{"exec", "-it", ""}, []string{"web"}},
		// Variadic commands do not offer again what was already typed; fixed-arity ones stop
		{[]string{"rmc", "web", "db", ""}, []string{"cache", "job"}},
		{[]string{"rmi", "nexus:9820/forgejo:latest", "nexus:9820/f"}, []string{"nexus:9820/forgejo:44.1.1"}},
		{[]string{"container", "inspect", "web", ""}, nil},
		{[]string{"exec", "web", ""}, nil},
		// Positional arguments of different kinds
		{[]string{"network", "connect", "b"}, []string{"bridge", "backend"}},
		{[]string{"network", "connect", "backend", "w"}, []string{"web"}},
		{[]string{"volume", "backup", ""}, []string{"pgdata", "esdata"}},
		{[]string{"image", "save", "out.tar", "nexus:9820/e"}, []string{"nexus:9820/elasticsearch:1.5.1"}},
		// Flags
		{[]string{"run", "--network", "ba"}, []string{"backend"}},
		{[]string{"run", "-v", "pg"}, []string{"pgdata:"}},
		{[]string{"vol", "restore", "-i", "nexus:9820/e"}, []string{"nexus:9820/elasticsearch:1.5.1"}},
		{[]string{"--runtime", ""}, []string{"docker", "podman", "containerd"}},
		{[]string{"blacklist", "add", "volume", "e"}, []string{"esdata"}},
	}
	for _, c := range cases {
		got, _ := complete(t, d, c.words...)
		if !slices.Equal(got, c.want) {
			t.Errorf("dtools %s<TAB> = %q; want %q", strings.Join(c.words, " "), got, c.want)
		}
	}
}

func TestCompletionDirectives(t *testing.T) {
	d := completionDaemon(t)
	const noFiles, noSpaceNoFiles, files, dirs, failed = ":4", ":6", ":0", ":16", ":1"
	cases := []struct {
		words     []string
		directive string
		want      []string
	}{
		{[]string{"push", ""}, noFiles, nil},
		{[]string{"lsc", ""}, noFiles, nil},
		// cp: either side can be CONTAINER:PATH, and the other is a host path
		{[]string{"cp", "w"}, noSpaceNoFiles, []string{"web:"}},
		{[]string{"cp", "./lo"}, files, nil},
		{[]string{"cp", "web:/etc/hosts", ""}, files, nil},
		{[]string{"cp", "./local", "c"}, noSpaceNoFiles, []string{"cache:"}},
		{[]string{"cp", "web:/e"}, noFiles, nil},
		{[]string{"run", "-v", "/srv"}, files, nil},
		{[]string{"image", "load", ""}, files, nil},
		{[]string{"image", "save", ""}, files, nil},
		{[]string{"build", ""}, dirs, nil},
		{[]string{"volume", "backup", "pgdata", ""}, files, nil},
	}
	for _, c := range cases {
		got, directive := complete(t, d, c.words...)
		if directive != c.directive || (c.want != nil && !slices.Equal(got, c.want)) {
			t.Errorf("dtools %s<TAB> = %q %s; want %q %s", strings.Join(c.words, " "), got, directive, c.want, c.directive)
		}
	}

	// An unreachable daemon yields no candidates, and nothing but the directive on stdout
	d.Reply("GET /v1.50/images/json", http.StatusInternalServerError, map[string]string{"message": "boom"})
	if got, directive := complete(t, d, "push", ""); len(got) != 0 || directive != failed {
		t.Errorf("failing daemon: push<TAB> = %q %s; want nothing, %s", got, directive, failed)
	}
}

// Completing a command's name must not reach the daemon: the root PersistentPreRun used to connect
// on every TAB, which took 5s when no runtime answered and printed its error to stdout, amid the candidates
func TestCompletionOfCommandNamesDoesNotProbeTheDaemon(t *testing.T) {
	d := completionDaemon(t)
	got, _ := complete(t, d, "pu")
	if !slices.Equal(got, []string{"pull", "push"}) {
		t.Errorf("pu<TAB> = %q; want pull, push", got)
	}
	if n := len(d.Requests()); n != 0 {
		t.Errorf("completing a command name sent %d request(s) to the daemon; want none", n)
	}
}

func TestCompletionOfBlacklistedNames(t *testing.T) {
	d := completionDaemon(t)
	testutil.CaptureStdout(t, func() {
		if err := blacklist.AddResource("container", []string{"web", "db"}); err != nil {
			t.Fatal(err)
		}
	})
	if got, _ := complete(t, d, "blacklist", "rmb", "container", "w"); !slices.Equal(got, []string{"web"}) {
		t.Errorf("blacklist rmb container w<TAB> = %q; want web", got)
	}
	if got, _ := complete(t, d, "blacklist", "rmb", "container", "web", ""); !slices.Equal(got, []string{"db"}) {
		t.Errorf("blacklist rmb container web <TAB> = %q; want db", got)
	}
}

// Every runnable command must decide what its arguments complete to: without a ValidArgsFunction,
// the shell falls back to completing file names, which is wrong for nearly all of dtools' commands
func TestEveryCommandHasCompletion(t *testing.T) {
	walk(rootCmd, nil, func(c *cobra.Command, path []string) {
		if c.Runnable() && !c.Hidden && c.ValidArgsFunction == nil {
			t.Errorf("dtools %s has no ValidArgsFunction (use noCompletion if it takes no resource names)", strings.Join(path, " "))
		}
	})
}
