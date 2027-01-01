package main

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

// Run the CLI in a separate process: flag.ExitOnError and main can exit.
func TestConfigCommand(t *testing.T) {
	if os.Getenv("ORUNMILA_TEST_CONFIG") != "1" {
		return
	}
	os.Args = append([]string{"orunmila"}, flag.Args()...)
	flag.CommandLine = flag.NewFlagSet("orunmila", flag.ExitOnError)
	log.SetOutput(os.Stderr)
	main()
}

func runConfigCommand(t *testing.T, db string, args ...string) (string, error) {
	t.Helper()
	exe, err := os.Executable()
	require.NoError(t, err)
	params := []string{"-test.run=^TestConfigCommand$", "--", "-db", db}
	cmd := exec.Command(exe, append(params, args...)...)
	cmd.Dir = filepath.Dir(db)
	cmd.Env = append(os.Environ(), "ORUNMILA_TEST_CONFIG=1")
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestDescribeSubcmd(t *testing.T) {
	db := filepath.Join(t.TempDir(), "catalog.db")
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"describe", "Books", "to", "read"}, "Books to read"},
		{[]string{"describe", "--", "-help", "and", "notes"}, "-help and notes"},
		{[]string{"describe", "Alice's -- list"}, "Alice's -- list"},
	} {
		out, err := runConfigCommand(t, db, tc.args...)
		require.NoError(t, err, out)
		out, err = runConfigCommand(t, db, "info")
		require.NoError(t, err, out)
		require.Contains(t, out, "[description]: "+tc.want+"\n")
	}

	out, err := runConfigCommand(t, db, "describe", "--")
	require.Error(t, err)
	require.Contains(t, out, "please provide a description")
	out, err = runConfigCommand(t, db, "info")
	require.NoError(t, err, out)
	require.Contains(t, out, "[description]: Alice's -- list\n")
}
