package main

import (
	"fmt"
	"os"
	"plugin"
)

func main() {
	// prepare db functions
	p, err := plugin.Open("database/psql_db/psql_db.so")
	if err != nil {
		panic(err)
	}

	db_connect_symbol, err := p.Lookup("DBconnect")
	if err != nil {
		panic(err)
	}

	db_close_symbol, err := p.Lookup("DBclose")
	if err != nil {
		panic(err)
	}

	DBconnect := db_connect_symbol.(func() error)
	DBclose := db_close_symbol.(func() error)

	// use prepared db functions
	err = DBconnect()
	if err != nil {
		fmt.Println("err:", err.Error())
		os.Exit(1)
	}
	fmt.Println("connected to database")

	err = DBclose()
	if err != nil {
		fmt.Println("err:", err.Error())
		os.Exit(1)
	}
	fmt.Println("closed the db")
}
