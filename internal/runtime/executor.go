package runtime

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
)

type Result struct {
	Output   string
	ExitCode int
	Error    error
}

func ExecuteCtx(ctx context.Context, cliName string, argv []string, env map[string]string) Result {
	return runCmd(exec.CommandContext(ctx, cliName, argv...), env)
}

func ExecuteRaw(command string) Result {
	return runCmd(exec.Command("sh", "-c", command), nil)
}

func ExecuteRawEnv(command string, env map[string]string) Result {
	return ExecuteRawCtx(context.Background(), command, env)
}

func ExecuteRawCtx(ctx context.Context, command string, env map[string]string) Result {
	return runCmd(exec.CommandContext(ctx, "sh", "-c", command), env)
}

func runCmd(cmd *exec.Cmd, env map[string]string) Result {
	if len(env) > 0 {
		full := os.Environ()
		for k, v := range env {
			if v != "" {
				full = append(full, k+"="+v)
			}
		}
		cmd.Env = full
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := stdout.String()
	if stderr.String() != "" {
		if output != "" {
			output += "\n"
		}
		output += stderr.String()
	}

	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = 1
		}
	}

	return Result{
		Output:   strings.TrimSpace(output),
		ExitCode: exitCode,
		Error:    err,
	}
}
