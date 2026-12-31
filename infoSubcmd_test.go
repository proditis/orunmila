package main

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInfoSubcmd(t *testing.T) {
	db := filepath.Join(t.TempDir(), "catalog.db")
	out, err := runConfigCommand(t, db, "info")
	require.NoError(t, err, out)
	require.Contains(t, out, "[dbname]: default\n")
	require.Contains(t, out, "[version]: 0.0.0\n")
	require.NotContains(t, out, "[description]")
}
