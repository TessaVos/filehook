//go:build integration

package integration_test

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

func TestCommandStarts(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "go", "run", "../../cmd/filehook")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("run FileHook command: %v\n%s", err, output)
	}
}
