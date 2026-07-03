package main

import (
	"database/sql"
	_ "modernc.org/sqlite"
	"os"
)

func main() {
	db, err := sql.Open("sqlite", "./journal_cache.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	if err := initDB(db); err != nil {
		panic(err)
	}

	notesDirectory := "./notes"

	if err := ExecuteCLI(db, notesDirectory); err != nil {
		os.Exit(1)
	}
}
