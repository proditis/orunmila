package main

import (
	"bytes"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCommandHelp(t *testing.T) {
	// Most subcommands use flag.ExitOnError, so run the real entry point
	// in a child process and check both its output and its exit status.
	if os.Getenv("ORUNMILA_TEST_HELP") == "1" {
		os.Args = append([]string{"orunmila"}, flag.Args()...)
		flag.CommandLine = flag.NewFlagSet("orunmila", flag.ExitOnError)
		// Match the flag package's default CommandLine, which delegates to flag.Usage.
		flag.CommandLine.Usage = func() { flag.Usage() }
		main()
		return
	}

	exe, err := os.Executable()
	if !assert.NoError(t, err) {
		return
	}
	for _, name := range []string{"", "add", "describe", "import", "info", "search", "vacuum"} {
		t.Run("help "+name, func(t *testing.T) {
			dir := t.TempDir()
			args := []string{"-test.run=^TestCommandHelp$", "--"}
			if name != "" {
				args = append(args, name)
			}
			cmd := exec.Command(exe, append(args, "-help")...)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "ORUNMILA_TEST_HELP=1")
			out, err := cmd.CombinedOutput()
			assert.NoError(t, err, string(out))
			assert.Contains(t, string(out), strings.TrimSpace("Usage of orunmila "+name)+":")
			if name == "" {
				assert.Contains(t, string(out), "orunmila <subcommand> -help")
			}
			assert.NoFileExists(t, filepath.Join(dir, "orunmila.db"))
		})
	}
}

func TestRegisterMainFlagsUsage(t *testing.T) {
	fs := flag.NewFlagSet("orunmila", flag.ContinueOnError)
	var buf bytes.Buffer
	fs.SetOutput(&buf)

	db, debug := registerMainFlags(fs)
	assert.NotNil(t, db)
	assert.NotNil(t, debug)
	assert.True(t, strings.HasSuffix(*db, "orunmila.db"))
	assert.False(t, *debug)

	fs.PrintDefaults()
	usage := buf.String()
	assert.NotContains(t, usage, "(default:")
	assert.Equal(t, 1, strings.Count(usage, "(default "))
	assert.Contains(t, usage, "the database filename")
}
