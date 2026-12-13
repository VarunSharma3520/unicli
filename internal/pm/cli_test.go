package pm

import (
	"bytes"
	"strings"
	"testing"

	"github.com/VarunSharma3520/unicli/internal/config"
	"github.com/spf13/cobra"
)

func TestCommandsExecutePackageLifecycle(t *testing.T) {
	m := testManager(t)
	settings := []config.Env{
		{Key: "UNICLI_INSTALL_PATH", Value: m.InstallDir},
		{Key: "UNICLI_CACHE_PATH", Value: m.CacheDir},
	}
	run := func(args ...string) (string, error) {
		t.Helper()
		commands, err := Commands(settings)
		if err != nil {
			return "", err
		}
		root := &cobra.Command{Use: "unicli", SilenceUsage: true, SilenceErrors: true}
		root.AddCommand(commands...)
		var output bytes.Buffer
		root.SetOut(&output)
		root.SetArgs(args)
		err = root.Execute()
		return output.String(), err
	}
	for _, step := range []struct {
		args []string
		want string
	}{
		{[]string{"ls"}, "No packages installed"},
		{[]string{"search", "docker"}, "docker"},
		{[]string{"install", "git"}, "Installed git"},
		{[]string{"ls"}, "git\t1.0.0"},
		{[]string{"info", "git"}, "Installed: true"},
		{[]string{"outdated"}, "up to date"},
		{[]string{"update", "git"}, "up to date"},
		{[]string{"update"}, "up to date"},
		{[]string{"clean"}, "Cache cleaned"},
		{[]string{"rm", "git"}, "Removed git"},
		{[]string{"ls"}, "No packages installed"},
	} {
		output, err := run(step.args...)
		if err != nil || !strings.Contains(output, step.want) {
			t.Fatalf("%v: output %q, error %v; want %q", step.args, output, err, step.want)
		}
	}
	if _, err := run("rm", "git"); err == nil {
		t.Fatal("removing an absent package returned success")
	}
}

func TestConfigurationSelectsHostedRegistry(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("UNICLI_REGISTRY_URL", config.DefaultRegistryURL)
	settings, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	m, err := New(settings)
	if err != nil {
		t.Fatal(err)
	}
	if m.SourceURL == nil || m.SourceURL.String() != "https://registry.unicli.varun.win" {
		t.Fatalf("source URL = %v", m.SourceURL)
	}
}
