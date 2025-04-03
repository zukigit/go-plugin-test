package database

import (
	"database/sql"
	"fmt"
)

// common database functions will be written here

func DBclose(db *sql.DB) error {
	if db == nil {
		return fmt.Errorf("db is nil")
	}

	return db.Close()
}
