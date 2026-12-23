//go:build linux

package runcexecutor

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/moby/buildkit/executor"
	"github.com/stretchr/testify/require"
)

func TestRuncRunInvalidContainerID(t *testing.T) {
	t.Parallel()

	tmpdir := t.TempDir()
	root := filepath.Join(tmpdir, "executor")
	require.NoError(t, os.MkdirAll(root, 0o711))

	w := &runcExecutor{
		root:    root,
		running: make(map[string]chan error),
	}

	for _, id := range []string{"../escape", "../../../../etc/cron.d/x", "a/b", "foo-bar"} {
		_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
		require.ErrorContains(t, err, "invalid container id", "id %q", id)
	}
	require.Empty(t, w.running)

	_, err := os.Lstat(filepath.Join(tmpdir, "escape"))
	require.ErrorIs(t, err, os.ErrNotExist, "bundle must not be created outside of the executor root")
}
