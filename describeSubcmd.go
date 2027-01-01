package main

import (
	"database/sql"
	"flag"
	"fmt"
	"os"
	"strings"

	log "github.com/sirupsen/logrus"
)

// parse args of the describe subcommand and exec it
func describeSubcmd(args []string) {

	describeCmd := flag.NewFlagSet("describe", flag.ExitOnError)

	describeCmd.SetOutput(flag.CommandLine.Output())

	describeCmd.Usage = func() {
		fmt.Fprint(describeCmd.Output(), "Set the database description\n\n")
		fmt.Fprintf(describeCmd.Output(), "Usage of orunmila describe:\n")
		fmt.Fprintf(describeCmd.Output(), "orunmila describe My Awesome Description\n\n")
		fmt.Fprintln(describeCmd.Output(), "  words strings\n\tdescription")
		describeCmd.PrintDefaults()
	}

	describeCmd.Parse(args)

	if describeCmd.NArg() < 1 {
		log.Errorln("please provide a description")
		flag.Usage()
		os.Exit(1)
	}

	createDbFileifNotExists(*dbPtr)
	dsn := fmt.Sprintf("file:%s?mode=rw", *dbPtr)
	db, err := sql.Open("sqlite3", dsn)
	check(err)
	defer db.Close()

	config := systemConfig{db: db}
	desc := strings.TrimSpace(strings.Join(describeCmd.Args(), " "))
	check(config.setDescription(desc))
}
