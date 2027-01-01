package main

import (
	"database/sql"
	"fmt"
	"io"
)

type systemConfig struct {
	db *sql.DB
}

func (c systemConfig) setDescription(description string) error {
	_, err := c.db.Exec("INSERT OR REPLACE INTO sysconfig(name,val) VALUES ('description', ?)", description)
	return err
}

func (c systemConfig) printInfo(out io.Writer) error {
	rows, err := c.db.Query("SELECT name, val FROM sysconfig")
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var name, val string
		if err := rows.Scan(&name, &val); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "[%s]: %s\n", name, val); err != nil {
			return err
		}
	}
	return rows.Err()
}
