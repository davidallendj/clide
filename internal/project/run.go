package project

import (
	"context"
	"io"
	"os/exec"
)

func (p *Project) Run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	return p.RunOutput(ctx, p.OutputPath(), args, stdin, stdout, stderr)
}

func (p *Project) RunOutput(ctx context.Context, path string, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = p.Path, stdin, stdout, stderr
	return cmd.Run()
}
