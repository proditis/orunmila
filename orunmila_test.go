package main

import (
	"bytes"
	"flag"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMain(t *testing.T) {
	t.Log(`SOFTFAIL: No idea how to pass custom arguments to subcmds`)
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
