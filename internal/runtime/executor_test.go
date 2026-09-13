package runtime

import (
	"context"
	"strings"
	"testing"
)

func TestExecuteMissingBinaryErrors(t *testing.T) {
	res := ExecuteCtx(context.Background(), "unicli-definitely-missing-binary", []string{"--x"}, nil)
	if res.Error == nil {
		t.Fatal("expected error for missing binary")
	}
}

func TestExecuteRawEcho(t *testing.T) {
	res := ExecuteRaw("echo hello")
	if res.Error != nil {
		t.Fatalf("echo failed: %v", res.Error)
	}
	if !strings.Contains(res.Output, "hello") {
		t.Fatalf("Output = %q", res.Output)
	}
	if res.ExitCode != 0 {
		t.Fatalf("ExitCode = %d", res.ExitCode)
	}
}

func TestExecuteRawEnvPassedThrough(t *testing.T) {
	res := ExecuteRawEnv("echo $UNICLI_TEST_VAR", map[string]string{"UNICLI_TEST_VAR": "abc123"})
	if res.Error != nil {
		t.Fatalf("echo failed: %v", res.Error)
	}
	if !strings.Contains(res.Output, "abc123") {
		t.Fatalf("env not passed through, Output = %q", res.Output)
	}
}

func TestExecuteRawFailingExit(t *testing.T) {
	res := ExecuteRaw("exit 3")
	if res.ExitCode != 3 {
		t.Fatalf("ExitCode = %d, want 3", res.ExitCode)
	}
}
