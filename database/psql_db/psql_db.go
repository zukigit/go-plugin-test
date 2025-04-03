package main

import (
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/zukigit/go-plugin/database"
)

var db *sql.DB

// psql database specific functions will be written here

func DBconnect() error {
	var err error
	dns := "postgres://zabbix:zabbix@moon.rhel9:5432/zabbix"

	// Get a database handle.
	db, err = sql.Open("pgx", dns)
	if err != nil {
		return err
	}

	return db.Ping()
}

func DBclose() error {
	return database.DBclose(db)
}
