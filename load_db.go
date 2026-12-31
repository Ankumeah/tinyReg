package main

import (
	"log"

	"github.com/Ankumeah/tinyReg/app"
	"github.com/Ankumeah/tinyReg/db"
	"github.com/Ankumeah/tinyReg/env"
)

func LoadDB() {
	dbFunc, ok := db.DBs[env.Env.DBType]
	if !ok {
		log.Fatalf("Unknown db type: %s\n", env.Env.StorageType)
	}

	db, err := dbFunc()
	if err != nil {
		log.Fatalf("Error getting db: %v\n", err)
	}

	if err := db.Init(); err != nil {
		log.Fatalf("Error getting db: %v\n", err)
	}

	app.App.DB = db
}
