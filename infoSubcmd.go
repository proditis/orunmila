package main

import (
	"database/sql"
	"flag"
	"fmt"
	"os"
)

// parse args of the info subcommand and exec it
func infoSubcmd(args []string) {
	infoCmd := flag.NewFlagSet("info", flag.ExitOnError)

	infoCmd.SetOutput(flag.CommandLine.Output())

	infoCmd.Usage = func() {
		fmt.Fprint(infoCmd.Output(), "Display database system configuration information\n\n")
		fmt.Fprintf(infoCmd.Output(), "Usage of orunmila info:\n")
		infoCmd.PrintDefaults()
		fmt.Fprintln(infoCmd.Output(), "\texample: orunmila [-db <db_path>] info")
	}

	// nothing to parse, just there to trigger the usage menu
	infoCmd.Parse(args)

	createDbFileifNotExists(*dbPtr)
	dsn := fmt.Sprintf("file:%s?mode=rw", *dbPtr)
	db, err := sql.Open("sqlite3", dsn)
	check(err)
	defer db.Close()

	config := systemConfig{db: db}
	check(config.printInfo(os.Stdout))
}
