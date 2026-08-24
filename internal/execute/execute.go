// Package execute runs the actual ECS Exec session by shelling out to the
// AWS CLI, which already knows how to drive the Session Manager plugin for
// an interactive session — reimplementing that protocol in Go would be
// pure risk for no benefit.
package execute

import (
	"context"
	"os"
	"os/exec"
)

// shellFallbackCmd tries bash first, falling back to sh for images (e.g.
// Alpine-based) that don't ship bash.
const shellFallbackCmd = `if command -v bash >/dev/null 2>&1; then exec bash; else exec sh; fi`

// Target identifies the ECS Exec session to open.
type Target struct {
	Cluster   string
	Task      string
	Container string
	Region    string
	Profile   string
}

// buildArgs constructs the `aws ecs execute-command` argument list for t.
func buildArgs(t Target) []string {
	args := []string{
		"ecs", "execute-command",
		"--cluster", t.Cluster,
		"--task", t.Task,
		"--container", t.Container,
		"--command", "sh -c '" + shellFallbackCmd + "'",
		"--interactive",
		"--region", t.Region,
	}
	if t.Profile != "" {
		args = append(args, "--profile", t.Profile)
	}
	return args
}

// Interactive runs `aws ecs execute-command` against t, attaching the
// current process's stdio so the resulting shell session is fully
// interactive. It requires the AWS CLI v2 and the Session Manager plugin to
// be installed, exactly as the original shell script did.
func Interactive(ctx context.Context, t Target) error {
	cmd := exec.CommandContext(ctx, "aws", buildArgs(t)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
