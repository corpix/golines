package formatter

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGoimportsUsesSourceDirectory(t *testing.T) {
	dir := t.TempDir()
	filename := filepath.Join(dir, "source.go")
	src := []byte("package example\n\nfunc encode() { json.Marshal(nil) }\n")
	sibling := []byte("package example\n\nvar json struct { Marshal func(any) }\n")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "sibling.go"), sibling, 0o644))

	formatter := &Executable{cmd: defaultFormatter}
	result, err := formatter.Format(context.Background(), filename, src)
	require.NoError(t, err)
	require.Equal(t, src, result)
}
