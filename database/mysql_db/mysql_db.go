package main

import (
	"database/sql"

	"github.com/go-sql-driver/mysql"
	"github.com/zukigit/go-plugin/database"
)

var db *sql.DB

// mysql database specific functions will be written here

func DBconnect() error {
	var err error
	cfg := mysql.Config{
		User:   "zabbix",
		Passwd: "zabbix",
		Net:    "tcp",
		Addr:   "moon.rhel9:3306",
		DBName: "zabbix",
	}

	// Get a database handle.
	db, err = sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return err
	}

	return db.Ping()
}

func DBselect() error {
	return database.DBclose(db)
}
